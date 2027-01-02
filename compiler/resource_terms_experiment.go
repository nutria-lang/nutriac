//go:build nutria_experimental_resources

package compiler

import (
	"sort"

	"github.com/nutria-lang/nutriac/token"
)

// ResourceExpression is a bounded nonnegative mathematical expression.
// The parameter is a zero-based declaration slot; lengths are measured at
// invocation entry. Consumers must use checked arithmetic and reject overflow.
type ResourceExpression struct {
	Op        string                `json:"op"`
	Value     *uint64               `json:"value,omitempty"`
	Parameter *int                  `json:"parameter,omitempty"`
	Name      string                `json:"name,omitempty"`
	Unit      string                `json:"unit,omitempty"`
	Args      []*ResourceExpression `json:"args,omitempty"`
	size      int
}

const maxResourceTerm = 64

// Keep every exported integer exactly representable by JSON consumers
// using binary64. Larger mathematical bounds become explicit unknowns.
const maxResourceNumber = uint64(1<<53 - 1)
const maxResourceReasons = 8
const maxResourceOperations = 64

func resConst(n uint64) *ResourceExpression {
	if n > maxResourceNumber {
		return nil
	}
	if n == 0 {
		return resZero
	}
	if n == 1 {
		return resOne
	}
	return &ResourceExpression{Op: "constant", Value: &n, size: 1}
}

var resZeroValue uint64
var resOneValue uint64 = 1
var resZero = &ResourceExpression{Op: "constant", Value: &resZeroValue, size: 1}
var resOne = &ResourceExpression{Op: "constant", Value: &resOneValue, size: 1}

func resLength(slot int, name, unit string) *ResourceExpression {
	return &ResourceExpression{Op: "entry_length", Parameter: &slot, Name: name, Unit: unit, size: 1}
}
func (t *ResourceExpression) zero() bool { return t != nil && t.Value != nil && *t.Value == 0 }
func (t *ResourceExpression) one() bool  { return t != nil && t.Value != nil && *t.Value == 1 }
func resCalc(op string, a, b uint64) (uint64, bool) {
	if a > maxResourceNumber || b > maxResourceNumber {
		return 0, false
	}
	switch op {
	case "add":
		if a <= maxResourceNumber-b {
			return a + b, true
		}
	case "multiply":
		if a == 0 || b <= maxResourceNumber/a {
			return a * b, true
		}
	case "max":
		return max(a, b), true
	}
	return 0, false
}
func resOp(op string, a, b *ResourceExpression) *ResourceExpression {
	if op == "multiply" && (a.zero() || b.zero()) {
		return resZero
	}
	if a == nil || b == nil {
		return nil
	}
	switch op {
	case "add", "max":
		if a.zero() {
			return b
		}
		if b.zero() {
			return a
		}
	case "multiply":
		if a.one() {
			return b
		}
		if b.one() {
			return a
		}
	}
	if a.Value != nil && b.Value != nil {
		n, ok := resCalc(op, *a.Value, *b.Value)
		if !ok {
			return nil
		}
		return resConst(n)
	}
	if op == "max" && a == b {
		return a
	}
	size := a.size + b.size + 1
	if size > maxResourceTerm {
		return nil
	}
	return &ResourceExpression{Op: op, Args: []*ResourceExpression{a, b}, size: size}
}
func (t *ResourceExpression) substitute(args []resourceValue) *ResourceExpression {
	if t == nil {
		return nil
	}
	switch t.Op {
	case "constant":
		return t
	case "entry_length":
		i := *t.Parameter
		if i < 0 || i >= len(args) || resUnit(args[i].kind) != t.Unit {
			return nil
		}
		return args[i].length
	default:
		return resOp(t.Op, t.Args[0].substitute(args), t.Args[1].substitute(args))
	}
}
func cloneResourceExpr(t *ResourceExpression) *ResourceExpression {
	if t == nil {
		return nil
	}
	v := *t
	if t.Value != nil {
		n := *t.Value
		v.Value = &n
	}
	if t.Parameter != nil {
		p := *t.Parameter
		v.Parameter = &p
	}
	if t.Args != nil {
		v.Args = make([]*ResourceExpression, len(t.Args))
		for i, a := range t.Args {
			v.Args[i] = cloneResourceExpr(a)
		}
	}
	return &v
}

// ResourceReason identifies why no finite bound was established. A source
// witness is informative, never authority or evidence of unbounded execution.
type ResourceReason struct {
	Code    string      `json:"code"`
	Witness FailureSite `json:"witness"`
}
type ResourceBound struct {
	Kind       string              `json:"kind"`
	Upper      *uint64             `json:"upper,omitempty"`
	Expression *ResourceExpression `json:"expression,omitempty"`
	Reasons    []ResourceReason    `json:"reasons,omitempty"`
	Truncated  bool                `json:"truncated,omitempty"`
}
type ResourceOperationBound struct {
	Operation string        `json:"operation"`
	Bound     ResourceBound `json:"bound"`
}
type ResourceSummary struct {
	ListElements  ResourceBound            `json:"list_elements"`
	DictEntries   ResourceBound            `json:"dict_entries"`
	SetMembers    ResourceBound            `json:"set_members"`
	ExternalCalls ResourceBound            `json:"external_calls"`
	Operations    []ResourceOperationBound `json:"operations"`
	// If false, additional operations may be present. A missing key is
	// never a zero bound in this case.
	OperationsComplete  bool             `json:"operations_complete"`
	OperationsReasons   []ResourceReason `json:"operations_reasons,omitempty"`
	OperationsTruncated bool             `json:"operations_truncated,omitempty"`
}
type resourceBound struct {
	term      *ResourceExpression
	reasons   []ResourceReason
	truncated bool
}

func resBound(t *ResourceExpression, reason ResourceReason) resourceBound {
	if t != nil {
		return resourceBound{term: t}
	}
	return resourceBound{reasons: []ResourceReason{reason}}
}
func resUnknown(reason ResourceReason) resourceBound { return resBound(nil, reason) }
func resKnown(t *ResourceExpression) resourceBound   { return resourceBound{term: t} }

// Preserve the first deterministic AST witness per reason identity. Another
// occurrence does not consume a witness slot. No arithmetic node has an unknown child.
func mergeResourceReasons(a, b resourceBound) resourceBound {
	out := resourceBound{truncated: a.truncated || b.truncated}
	for _, rs := range [][]ResourceReason{a.reasons, b.reasons} {
		for _, r := range rs {
			exists := false
			for _, old := range out.reasons {
				if old.Code == r.Code && old.Witness.Operation == r.Witness.Operation {
					exists = true
					break
				}
			}
			if exists {
				continue
			}
			if len(out.reasons) == maxResourceReasons {
				out.truncated = true
				continue
			}
			out.reasons = append(out.reasons, r)
		}
	}
	return out
}
func (a resourceBound) combine(op string, b resourceBound, reason ResourceReason) resourceBound {
	if op == "multiply" && (a.term.zero() || b.term.zero()) {
		return resKnown(resZero)
	}
	if a.term == nil || b.term == nil {
		return mergeResourceReasons(a, b)
	}
	return resBound(resOp(op, a.term, b.term), reason)
}
func (a resourceBound) sub(args []resourceValue, reason ResourceReason) resourceBound {
	if a.term == nil {
		return a
	}
	return resBound(a.term.substitute(args), reason)
}
func (a resourceBound) report() ResourceBound {
	if a.term != nil {
		if a.term.Value != nil {
			n := *a.term.Value
			return ResourceBound{Kind: "bounded", Upper: &n}
		}
		return ResourceBound{Kind: "bounded", Expression: cloneResourceExpr(a.term)}
	}
	reasons := append([]ResourceReason(nil), a.reasons...)
	sort.Slice(reasons, func(i, j int) bool {
		if reasons[i].Code != reasons[j].Code {
			return reasons[i].Code < reasons[j].Code
		}
		return reasons[i].Witness.Operation < reasons[j].Witness.Operation
	})
	return ResourceBound{Kind: "unknown", Reasons: reasons, Truncated: a.truncated}
}

const (
	resourceList = iota
	resourceDict
	resourceSet
	resourceExternal
	resourceKinds
)

type resourceCosts struct {
	bounds         [resourceKinds]resourceBound
	operations     map[string]resourceBound
	wildcard       resourceBound // zero = no unresolved operation identity
	operationLimit *ResourceReason
}

func zeroResources() resourceCosts {
	z := resKnown(resZero)
	return resourceCosts{bounds: [resourceKinds]resourceBound{z, z, z, z}, wildcard: z}
}
func unknownResources(r ResourceReason) resourceCosts {
	u := resUnknown(r)
	return resourceCosts{bounds: [resourceKinds]resourceBound{u, u, u, u}, wildcard: u}
}
func growth(kind int, t *ResourceExpression, r ResourceReason) resourceCosts {
	c := zeroResources()
	c.bounds[kind] = resBound(t, r)
	return c
}
func operationCost(key string) resourceCosts {
	c := zeroResources()
	c.bounds[resourceExternal] = resKnown(resOne)
	c.operations = map[string]resourceBound{key: resKnown(resOne)}
	return c
}
func (c resourceCosts) combine(op string, d resourceCosts, r ResourceReason) resourceCosts {
	out := zeroResources()
	for i := range c.bounds {
		out.bounds[i] = c.bounds[i].combine(op, d.bounds[i], r)
	}
	out.wildcard = c.wildcard.combine(op, d.wildcard, r)
	out.operationLimit = c.operationLimit
	if out.operationLimit == nil {
		out.operationLimit = d.operationLimit
	}
	if len(c.operations) == 0 {
		out.operations = d.operations
		return out
	}
	if len(d.operations) == 0 {
		out.operations = c.operations
		return out
	}
	if len(c.operations)+len(d.operations) > 0 {
		out.operations = make(map[string]resourceBound, len(c.operations)+len(d.operations))
		for key, a := range c.operations {
			if b, ok := d.operations[key]; ok {
				out.operations[key] = a.combine(op, b, r)
			} else {
				out.operations[key] = a
			}
		}
		for key, b := range d.operations {
			if _, ok := c.operations[key]; !ok {
				out.operations[key] = b
			}
		}
	}
	if len(out.operations) > maxResourceOperations {
		keys := make([]string, 0, len(out.operations))
		for k := range out.operations {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys[maxResourceOperations:] {
			delete(out.operations, k)
		}
		r.Code = "operation_limit"
		r.Witness.Operation = "operation_inventory"
		if out.operationLimit == nil {
			out.operationLimit = &r
		}
	}
	return out
}
func (c resourceCosts) repeat(n *ResourceExpression, r ResourceReason) resourceCosts {
	if n.zero() {
		return zeroResources()
	}
	count := resBound(n, r)
	out := zeroResources()
	for i, b := range c.bounds {
		out.bounds[i] = b.combine("multiply", count, r)
	}
	out.wildcard = c.wildcard.combine("multiply", count, r)
	out.operationLimit = c.operationLimit
	if len(c.operations) > 0 {
		out.operations = make(map[string]resourceBound, len(c.operations))
		for k, b := range c.operations {
			out.operations[k] = b.combine("multiply", count, r)
		}
	}
	return out
}
func (c resourceCosts) substitute(args []resourceValue, r ResourceReason) resourceCosts {
	out := zeroResources()
	for i, b := range c.bounds {
		out.bounds[i] = b.sub(args, r)
	}
	out.wildcard = c.wildcard.sub(args, r)
	out.operationLimit = c.operationLimit
	if len(c.operations) > 0 {
		out.operations = make(map[string]resourceBound, len(c.operations))
		for k, b := range c.operations {
			out.operations[k] = b.sub(args, r)
		}
	}
	return out
}

// Bound expression/witness materialization independently of analysis work.
// Minimal summaries still preserve constant and zero bounds for every
// function. A projection cutoff is explicit, not a silently shortened formula.
func (c resourceCosts) projectionUnits() int {
	units := func(b resourceBound) int {
		if b.term != nil {
			return b.term.size + 1
		}
		return len(b.reasons) + 1
	}
	n := units(c.wildcard)
	for _, b := range c.bounds {
		n += units(b)
	}
	for _, b := range c.operations {
		n += units(b) + 1
	}
	return n
}
func (c resourceCosts) compactProjection(r ResourceReason) resourceCosts {
	compact := func(b resourceBound) resourceBound {
		if b.term != nil && b.term.Value == nil {
			return resUnknown(r)
		}
		if len(b.reasons) > 1 {
			b.reasons = append([]ResourceReason(nil), b.reasons[:1]...)
			b.truncated = true
		}
		return b
	}
	for i, b := range c.bounds {
		c.bounds[i] = compact(b)
	}
	c.wildcard = compact(c.wildcard)
	if len(c.operations) > 0 {
		c.operations = nil
		c.operationLimit = &r
	}
	return c
}

func (c resourceCosts) report() *ResourceSummary {
	out := &ResourceSummary{ListElements: c.bounds[0].report(), DictEntries: c.bounds[1].report(), SetMembers: c.bounds[2].report(), ExternalCalls: c.bounds[3].report(),
		Operations: make([]ResourceOperationBound, 0, len(c.operations)), OperationsComplete: c.wildcard.term.zero() && c.operationLimit == nil}
	if !out.OperationsComplete {
		evidence := c.wildcard
		if c.operationLimit != nil {
			evidence = mergeResourceReasons(evidence, resUnknown(*c.operationLimit))
			evidence.truncated = true
		}
		w := evidence.report()
		out.OperationsReasons = w.Reasons
		out.OperationsTruncated = w.Truncated
	}
	keys := make([]string, 0, len(c.operations))
	for k := range c.operations {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b := c.operations[k]
		if !c.wildcard.term.zero() {
			b = mergeResourceReasons(b, c.wildcard)
		}
		out.Operations = append(out.Operations, ResourceOperationBound{k, b.report()})
	}
	return out
}
func cloneResourceBound(b ResourceBound) ResourceBound {
	if b.Upper != nil {
		v := *b.Upper
		b.Upper = &v
	}
	b.Expression = cloneResourceExpr(b.Expression)
	b.Reasons = append([]ResourceReason(nil), b.Reasons...)
	return b
}
func (s *EffectSummary) cloneResources() {
	if s.Resources == nil {
		return
	}
	c := *s.Resources
	c.ListElements = cloneResourceBound(c.ListElements)
	c.DictEntries = cloneResourceBound(c.DictEntries)
	c.SetMembers = cloneResourceBound(c.SetMembers)
	c.ExternalCalls = cloneResourceBound(c.ExternalCalls)
	c.OperationsReasons = append([]ResourceReason(nil), c.OperationsReasons...)
	if c.Operations != nil {
		c.Operations = append(make([]ResourceOperationBound, 0, len(c.Operations)), c.Operations...)
		for i := range c.Operations {
			c.Operations[i].Bound = cloneResourceBound(c.Operations[i].Bound)
		}
	}
	s.Resources = &c
}
func resReason(a *effectAnalysis, at token.Pos, code, op string) ResourceReason {
	return ResourceReason{Code: code, Witness: a.failures.site(at, op)}
}
