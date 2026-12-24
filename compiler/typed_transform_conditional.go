//go:build !nutria_experimental_typed_loop || nutria_experimental_parallel

// Copyright 2026 Naren Yellavula
// SPDX-License-Identifier: Apache-2.0

package compiler

import (
	"math"

	"github.com/nutria-lang/nutriac/ast"
)

// This experiment reuses the typed loop lowerer and its fused branch
// executor. Only forward conditional control flow and scalar returns are
// eligible; every reachable path must explicitly return the same kind.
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

func lowerConditionalTypedTransform(fn *function, f *frame, l *loopLowerer, p *loopPlan, filter bool) *typedTransformPlan {
	// transformItem charges once before entering the callback.
	l.tick()
	returns := conditionalReturns{result: l.register(loopInt)}
	if !returns.block(l, f, fn.decl.Body, 0) || l.bad || len(p.slots) != 0 || returns.kind == 0 || filter && returns.kind != loopBool {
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
	return &typedTransformPlan{fast: fast, input: p.iteratorKind, output: returns.kind, result: uint8(returns.result), conditional: true, minSteps: uint16(low), steps: high}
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

func (p *typedTransformPlan) conditionalChunk(items []any, out []any, selected []bool) (int, int, bool) {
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
		used, ok := p.fast.execute(&regs, 0, int64(bits), int64(bits), true, int64(p.steps))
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
