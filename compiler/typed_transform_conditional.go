//go:build nutria_experimental_conditional_transform && (!nutria_experimental_typed_loop || nutria_experimental_parallel)

// Copyright 2026 Naren Yellavula
// SPDX-License-Identifier: Apache-2.0

package compiler

import (
	"math"
	"sync"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

// This experiment reuses the typed loop lowerer and its fused branch
// executor. Only forward conditional control flow and scalar returns are
// eligible; every reachable path must explicitly return the same kind.
type conditionalTransformPlan struct {
	fast               loopFastPlan
	input, output      loopType
	result             uint8
	minSteps, maxSteps int
}

type conditionalReturns struct {
	result int
	kind   loopType
	jumps  []int
}

func (r *conditionalReturns) block(l *loopLowerer, f *frame, body []ast.Stmt, depth int) bool {
	if depth > 16 {
		l.bad = true
		return false
	}
	for i, s := range body {
		if l.bad {
			return false
		}
		l.tick() // the original statement charge
		switch s.Kind {
		case "ret":
			if s.Value == nil || i != len(body)-1 {
				l.bad = true
				return false
			}
			value, kind := l.expression(f, s.Value, 1)
			if l.bad || kind == 0 || r.kind != 0 && r.kind != kind {
				l.bad = true
				return false
			}
			r.kind = kind
			l.emit(loopInstruction{op: loopCopy, dst: r.result, a: value})
			r.jumps = append(r.jumps, l.emit(loopInstruction{op: loopJump}))
			return !l.bad
		case "if":
			condition, kind := l.expression(f, s.Value, 1)
			if l.bad || kind != loopBool {
				l.bad = true
				return false
			}
			branch := l.emit(loopInstruction{op: loopBranch, a: condition})
			thenReturns := r.block(l, f, s.Body, depth+1)
			if l.bad {
				return false
			}
			var elseReturns bool
			if len(s.Else) != 0 {
				skip := l.emit(loopInstruction{op: loopJump})
				l.plan.code[branch].dst = len(l.plan.code)
				elseReturns = r.block(l, f, s.Else, depth+1)
				l.plan.code[skip].dst = len(l.plan.code)
			} else {
				l.plan.code[branch].dst = len(l.plan.code)
			}
			if l.bad {
				return false
			}
			if thenReturns && elseReturns {
				if i != len(body)-1 {
					l.bad = true
				}
				return !l.bad
			}
		default:
			l.bad = true
			return false
		}
	}
	return false
}

func lowerConditionalTypedTransform(fn *function, first any, filter bool) *conditionalTransformPlan {
	if fn.anonymous || len(fn.captured) != 0 || len(fn.decl.Params) != 1 ||
		fn.decl.Receiver.Text != "" || len(fn.decl.Body) == 0 ||
		len(fn.decl.Body) == 1 && fn.decl.Body[0].Kind == "ret" ||
		fn.decl.Params[0].Text == "_" {
		return nil
	}
	kind, _ := loopScalar(first)
	if kind != loopInt && kind != loopFloat {
		return nil
	}
	for _, c := range fn.contracts {
		if c.slot != 0 || c.enum != nil || c.record != nil || c.timestamp || c.kind != typedTransformContract(kind) {
			return nil
		}
	}
	f := frame{fn: fn}
	f.params[0] = first
	p := &loopPlan{iteratorKind: kind}
	l := loopLowerer{plan: p, names: map[string]int{}, kinds: map[int]loopType{}, iterator: fn.decl.Params[0].Text}
	p.index = l.register(kind)
	l.names[l.iterator] = p.index
	// transformItem charges once before entering the callback.
	l.tick()
	returns := conditionalReturns{result: l.register(loopInt)}
	if !returns.block(&l, &f, fn.decl.Body, 0) || l.bad || len(p.slots) != 0 || returns.kind == 0 || filter && returns.kind != loopBool {
		return nil
	}
	if fn.decl.Return != nil && (fn.returnEnum != nil || fn.returnRecord != nil || fn.returnTimestamp || fn.decl.Return.Type.Text != typedTransformContract(returns.kind)) {
		return nil
	}
	for _, jump := range returns.jumps {
		p.code[jump].dst = len(p.code)
	}
	fast := fuseLoopPlan(p)
	low, high, ok := conditionalPathCosts(fast.code)
	if !ok {
		return nil
	}
	return &conditionalTransformPlan{fast: fast, input: kind, output: returns.kind, result: uint8(returns.result), minSteps: low, maxSteps: high}
}

// All branches in an accepted callback point forward. Compute the
// shortest and longest logical charge over complete paths, not an average
// or the sum of mutually exclusive branches. A conservative upper bound
// permits bounded speculation without changing error or budget ordering.
func conditionalPathCosts(code []loopFastInstruction) (int, int, bool) {
	if len(code) == 0 || len(code) > 512 {
		return 0, 0, false
	}
	type costs struct{ low, high int }
	var bounds [513]costs
	for i := len(code) - 1; i >= 0; i-- {
		next := bounds[i+1]
		op := code[i]
		switch op.op {
		case fastCharge:
			next.low += int(op.steps)
			next.high += int(op.steps)
		case fastJump, fastBranch, fastCompareBranch:
			target := int(op.target)
			if target <= i || target > len(code) {
				return 0, 0, false
			}
			b := bounds[target]
			if op.op == fastJump {
				next = b
			} else {
				next.low = min(next.low, b.low)
				next.high = max(next.high, b.high)
			}
		}
		bounds[i] = next
	}
	low, high := bounds[0].low, bounds[0].high
	return low, high, low > 0 && high <= 512
}

func (p *conditionalTransformPlan) conditionalChunk(items []any, out []any, selected []bool) (int, int, bool) {
	var regs [loopMaxRegisters]uint64
	count, steps := 0, 0
	for i, item := range items {
		kind, bits := loopScalar(item)
		if kind != p.input {
			return 0, 0, false
		}
		// The existing fast executor initializes its input register and
		// runs exactly one iteration when start=end and inclusive is true.
		// The bit pattern is round-tripped, including signed Float bits.
		// No callback or user operation runs on the speculative path.
		used, ok := p.fast.execute(&regs, 0, int64(bits), int64(bits), true, int64(p.maxSteps))
		if !ok {
			return 0, 0, false
		}
		steps += int(used)
		switch p.output {
		case loopInt:
			out[i] = int64(regs[p.result])
		case loopFloat:
			out[i] = math.Float64frombits(regs[p.result])
		case loopBool:
			keep := regs[p.result] != 0
			if selected != nil {
				selected[i] = keep
				if keep {
					count++
				}
			} else {
				out[i] = keep
			}
		default:
			return 0, 0, false
		}
	}
	return count, steps, true
}

// Cold conditional lowering is materially more expensive than straight-line
// planning. Keep its admission threshold independent of the eight-item
// straight-line minimum; reject before allocating a conditional plan.
const conditionalTransformMinItems = 64

// The entry point is reachable only in the opt-in build after the regular
// transform entry guards have passed. Use the same worker-count policy,
// result compaction and guarded replay; keep the ordinary plan/worker
// layout unchanged until this experiment is considered for graduation.
func (m *machine) tryConditionalTransform(at token.Pos, xs *list, fn *function, filter, parallel bool) (*list, bool) {
	if len(xs.items) < conditionalTransformMinItems {
		return nil, false
	}
	p := lowerConditionalTypedTransform(fn, xs.items[0], filter)
	if p == nil {
		return nil, false
	}
	remaining := DefaultRunSteps + m.stepBudgetDelta - m.steps
	if p.maxSteps <= 0 || remaining < 0 || len(xs.items) > remaining/p.maxSteps {
		if parallel {
			return m.replayTransform(at, xs, fn, filter), true
		}
		return nil, false
	}
	var out []any
	var selected []bool
	if filter {
		selected = make([]bool, len(xs.items))
	} else {
		out = make([]any, len(xs.items))
	}
	var count, actualSteps int
	ok := true
	workers := 0
	if parallel {
		workers = m.parallelWorkerCount(len(xs.items), p.minSteps, filter)
	}
	if workers != 0 {
		m.parallelRuns++
		var wg sync.WaitGroup
		var success [8]bool
		var counts, steps [8]int
		for i := 0; i < workers; i++ {
			start, end := len(xs.items)*i/workers, len(xs.items)*(i+1)/workers
			wg.Add(1)
			go func(i, start, end int) {
				defer wg.Done()
				if filter {
					counts[i], steps[i], success[i] = p.conditionalChunk(xs.items[start:end], nil, selected[start:end])
				} else {
					counts[i], steps[i], success[i] = p.conditionalChunk(xs.items[start:end], out[start:end], nil)
				}
			}(i, start, end)
		}
		wg.Wait()
		for i := 0; i < workers; i++ {
			ok = ok && success[i]
			count += counts[i]
			actualSteps += steps[i]
		}
	} else {
		count, actualSteps, ok = p.conditionalChunk(xs.items, out, selected)
	}
	if !ok {
		m.typedTransformFallbacks++
		if parallel {
			m.parallelReplays++
			return m.replayTransform(at, xs, fn, filter), true
		}
		return m.seqTransform(at, xs, fn, filter, false), true
	}
	m.charge(at, actualSteps)
	m.typedTransformHits++
	if filter {
		return filterResult(xs.items, selected, count), true
	}
	return &list{items: out}, true
}
