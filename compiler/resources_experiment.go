//go:build nutria_experimental_resources

package compiler

import (
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

const ExperimentalResourcesAvailable = true
const resourceAnalysisWork = 100000
const resourceCallLimit = 65536
const resourceNodeLimit = 4096
const resourceProjectionUnits = 64 << 10

// EffectSummary extends the regular nine-field layout only in the opt-in build.
type EffectSummary struct {
	Package   string           `json:"package"`
	Name      string           `json:"name"`
	File      string           `json:"file"`
	Line      int              `json:"line"`
	Effects   []string         `json:"effects"`
	Unknown   bool             `json:"unknown"`
	MayFail   bool             `json:"may_fail"`
	Pure      bool             `json:"pure"`
	Failures  *FailureSummary  `json:"failures,omitempty"`
	Resources *ResourceSummary `json:"resources,omitempty"`
}
type resourceCall struct{ callee, callback effectValue }
type resourceEffectState struct {
	resourceCalls                  map[*ast.Expr]resourceCall
	resourceAnalysis               *resourceAnalysis
	resourceAdmitted               map[*effectNode]bool
	resourceScanned                map[*effectNode]bool
	resourcePending                []*effectNode
	resourcePriority, resourceRest bool
	resourceScanGroups             map[*effectNode]int
	resourceScanGroup              int
}

func (a *effectAnalysis) enableResources(enabled bool) {
	if enabled {
		a.resourceCalls = make(map[*ast.Expr]resourceCall)
		a.resourceAdmitted = make(map[*effectNode]bool)
		a.resourceScanned = make(map[*effectNode]bool)
	}
}
func (a *effectAnalysis) admitResourceNode(n *effectNode) bool {
	if n == nil {
		return false
	}
	if a.resourceAdmitted[n] {
		return true
	}
	if len(a.resourceAdmitted) >= resourceNodeLimit {
		return false
	}
	a.resourceAdmitted[n] = true
	return true
}

// Scan selected roots and their resolved callees before unrelated named
// declarations spend the resource-only node/call capture allowance. Ordinary
// effect and failure discovery still visits every declaration.
func (a *effectAnalysis) scanResourceRoots(namedCount int, entryOnly bool, entries ...*function) bool {
	if a.resourceCalls == nil {
		return false
	}
	// Every ordinary named scan (including recursively discovered closures)
	// forms a contiguous group of discovery events. Remember its position
	// in the original declaration order, independently of resource admission.
	a.resourceScanGroups = make(map[*effectNode]int, namedCount)
	for i, n := range a.nodes[:namedCount] {
		a.resourceScanGroups[n] = i
	}
	a.resourcePriority = true
	roots := make(map[*function]bool, len(entries))
	for _, f := range entries {
		roots[f] = true
	}
	for _, n := range a.nodes[:namedCount] {
		if roots[n.fn] && a.admitResourceNode(n) {
			a.resourcePending = append(a.resourcePending, n)
		}
	}
	for i := 0; i < len(a.resourcePending); i++ {
		n := a.resourcePending[i]
		if !a.resourceScanned[n] {
			a.scan(n, nil)
		}
	}
	a.resourcePriority = false
	a.resourcePending = nil
	a.resourceRest = !entryOnly
	for _, n := range a.nodes[:namedCount] {
		if !a.resourceScanned[n] {
			a.scan(n, nil)
		}
	}
	a.resourceRest = false
	a.restoreResourceDiscoveryOrder(namedCount)
	return true
}
func (a *effectAnalysis) resourceScanStart(n *effectNode) {
	if a.resourceCalls == nil {
		return
	}
	if a.resourceScanGroups != nil {
		if group, exists := a.resourceScanGroups[n]; exists {
			a.resourceScanGroup = group
		} else {
			// Closure scanning is synchronous within its named owner.
			a.resourceScanGroups[n] = a.resourceScanGroup
		}
	}
	if a.resourcePriority || a.resourceRest {
		a.admitResourceNode(n)
	}
	// Only retain scan flags for admitted nodes. The remaining named pass
	// visits each unadmitted node once; closure discovery owns its own cache.
	if a.resourceAdmitted[n] {
		a.resourceScanned[n] = true
	}
}

// Restore the exact legacy named/closure discovery and reverse-edge order
// before any effect or failure fixed point runs. Stable grouping preserves
// intra-declaration order, including calls interleaved with nested closures;
// sorting by the closure's own location or by call site alone would not.
// No failure identity is dropped or rediscovered.
func (a *effectAnalysis) restoreResourceDiscoveryOrder(namedCount int) {
	groups := a.resourceScanGroups
	cmpNode := func(x, y *effectNode) int { return groups[x] - groups[y] }
	cmpFailure := func(x, y failureCall) int { return cmpNode(x.caller, y.caller) }
	closures := a.nodes[namedCount:]
	if !slices.IsSortedFunc(closures, cmpNode) {
		slices.SortStableFunc(closures, cmpNode)
	}
	for _, n := range a.nodes {
		if !slices.IsSortedFunc(n.callers, cmpNode) {
			slices.SortStableFunc(n.callers, cmpNode)
		}
		if a.failures != nil {
			if f := a.failures.nodes[n]; f != nil && !slices.IsSortedFunc(f.callers, cmpFailure) {
				slices.SortStableFunc(f.callers, cmpFailure)
			}
		}
	}
	a.resourceScanGroups = nil
}
func (a *effectAnalysis) resourceCaptureEnabled(n *effectNode) bool {
	return a.resourceAdmitted[n] && len(a.resourceCalls) < resourceCallLimit
}
func (a *effectAnalysis) recordResourceCall(e *ast.Expr, callee, callback effectValue) {
	if len(a.resourceCalls) >= resourceCallLimit {
		return
	}
	a.resourceCalls[e] = resourceCall{callee, callback}
	if a.resourcePriority {
		for _, target := range []*effectNode{callee.target, callback.target} {
			if target != nil && !a.resourceAdmitted[target] && a.admitResourceNode(target) {
				a.resourcePending = append(a.resourcePending, target)
			}
		}
	}
}
func (a *effectAnalysis) finishResources(entryOnly bool, entries ...*function) {
	if a.resourceCalls == nil {
		return
	}
	r := &resourceAnalysis{effects: a, states: make(map[*effectNode]*resourceState), remaining: resourceAnalysisWork, zeroRemaining: resourceAnalysisWork}
	a.resourceAnalysis = r
	for n := range a.resourceAdmitted {
		r.states[n] = &resourceState{}
	}
	roots := make(map[*function]bool, len(entries))
	for _, f := range entries {
		roots[f] = true
	}
	for _, n := range a.nodes {
		if roots[n.fn] {
			r.analyze(n, 0, n.fn.decl.Name.At)
		}
	}
	budget := resourceProjectionUnits
	freeze := func(n *effectNode) {
		state := r.states[n]
		if state == nil {
			return
		}
		if !state.done {
			state.cost = r.unknown(n.fn.decl.Name.At, "analysis_limit")
			state.done = true
		}
		state.cost = r.applyZero(state, state.cost)
		units := state.cost.projectionUnits()
		if units <= budget {
			state.fullProjection = true
			budget -= units
		}
	}
	for _, n := range a.nodes {
		if roots[n.fn] {
			freeze(n)
		}
	}
	if entryOnly {
		return
	}
	for _, n := range a.nodes {
		if !roots[n.fn] && r.states[n] != nil {
			r.analyze(n, 0, n.fn.decl.Name.At)
		}
	}
	for _, n := range a.nodes {
		if !roots[n.fn] {
			freeze(n)
		}
	}
}
func (a *effectAnalysis) resourceSummary(n *effectNode, s *EffectSummary) {
	if r := a.resourceAnalysis; r != nil {
		if state := r.states[n]; state != nil && state.done {
			cost := state.cost
			if !state.fullProjection {
				cost = cost.compactProjection(resReason(a, n.fn.decl.Name.At, "report_limit", "function"))
			}
			s.Resources = cost.report()
		} else {
			c := unknownResources(resReason(a, n.fn.decl.Name.At, "analysis_limit", "function"))
			if state != nil {
				c = r.applyZero(state, c)
			}
			s.Resources = c.report()
		}
	}
}

// InspectResourceEffects opts into resource discovery without executing source.
func InspectResourceEffects(filename string, entryOnly bool) (EffectReport, CheckResult) {
	return inspectEffectsWithResources(filename, entryOnly, true)
}

type resourceAnalysis struct {
	effects                  *effectAnalysis
	states                   map[*effectNode]*resourceState
	collecting               *resourceZeroNode
	zeroNodes                map[*effectNode]*resourceZeroNode
	zeroQueue                []*resourceZeroNode
	remaining, zeroRemaining int
}
type resourceState struct {
	cost           resourceCosts
	mayGrow        uint8
	zeroProven     bool
	active, done   bool
	fullProjection bool
}

func (a *resourceAnalysis) reason(at token.Pos, code, op string) ResourceReason {
	return resReason(a.effects, at, code, op)
}
func (a *resourceAnalysis) unknown(at token.Pos, code string) resourceCosts {
	return unknownResources(a.reason(at, code, "analysis"))
}
func (a *resourceAnalysis) analyze(n *effectNode, depth int, at token.Pos) resourceCosts {
	state := a.states[n]
	if state == nil {
		if n != nil {
			return a.unknown(at, "analysis_limit")
		}
		return a.unknown(at, "unresolved_call")
	}
	if a.collecting != nil {
		dep := a.zeroNode(n)
		dep.callers = append(dep.callers, a.collecting)
		return zeroResources()
	}
	if state.done {
		return a.applyZero(state, state.cost)
	}
	if depth >= 64 || state.active || a.remaining <= 0 {
		a.proveZero(n)
		reason := "recursion"
		if !state.active {
			reason = "analysis_limit"
		}
		return a.applyZero(state, a.unknown(at, reason))
	}
	state.active = true
	state.cost = a.applyZero(state, a.scan(n, depth))
	state.active = false
	state.done = true
	return state.cost
}
func (a *resourceAnalysis) applyZero(s *resourceState, c resourceCosts) resourceCosts {
	if s.zeroProven {
		for i := range c.bounds {
			if s.mayGrow&(1<<uint(i)) == 0 {
				c.bounds[i] = resKnown(resZero)
			}
		}
		if c.bounds[resourceExternal].term.zero() {
			c.operations = nil
			c.operationLimit = nil
			c.wildcard = resKnown(resZero)
		}
	}
	return c
}

// Each proof visits only the transitive resource-call graph of its root.
// A successful proof can be reused; an interrupted scan proves nothing.
type resourceZeroNode struct {
	node    *effectNode
	callers []*resourceZeroNode
	mayGrow uint8
}

func (a *resourceAnalysis) zeroNode(n *effectNode) *resourceZeroNode {
	if z := a.zeroNodes[n]; z != nil {
		return z
	}
	z := &resourceZeroNode{node: n}
	a.zeroNodes[n] = z
	a.zeroQueue = append(a.zeroQueue, z)
	return z
}
func (a *resourceAnalysis) proveZero(n *effectNode) {
	if a.states[n].zeroProven || a.zeroRemaining <= 0 {
		return
	}
	prior := a.remaining
	a.remaining = a.zeroRemaining
	a.zeroNodes = make(map[*effectNode]*resourceZeroNode)
	a.zeroNode(n)
	defer func() {
		a.collecting = nil
		a.zeroNodes = nil
		a.zeroQueue = nil
		a.zeroRemaining = a.remaining
		a.remaining = prior
	}()
	var growing []*resourceZeroNode
	for i := 0; i < len(a.zeroQueue); i++ {
		if a.remaining <= 0 {
			return
		}
		z := a.zeroQueue[i]
		state := a.states[z.node]
		if state.zeroProven {
			z.mayGrow = state.mayGrow
		} else {
			a.collecting = z
			for j, b := range a.scan(z.node, 0).bounds {
				if !b.term.zero() {
					z.mayGrow |= 1 << uint(j)
				}
			}
		}
		if z.mayGrow != 0 {
			growing = append(growing, z)
		}
	}
	if a.remaining <= 0 {
		return
	}
	for i := 0; i < len(growing); i++ {
		for _, caller := range growing[i].callers {
			if u := caller.mayGrow | growing[i].mayGrow; u != caller.mayGrow {
				caller.mayGrow = u
				growing = append(growing, caller)
			}
		}
	}
	for _, z := range a.zeroQueue {
		state := a.states[z.node]
		state.mayGrow, state.zeroProven = z.mayGrow, true
	}
}

type resourceValue struct {
	kind       string
	length     *ResourceExpression // monotone upper bound
	intLength  *ResourceExpression // nonnegative upper bound from Len
	integer    int64
	literalInt bool
	stable     bool
}

func resUnit(kind string) string {
	switch kind {
	case "List":
		return "list_elements"
	case "Dict":
		return "dict_entries"
	case "Set":
		return "set_members"
	case "String":
		return "unicode_codepoints"
	}
	return ""
}
func resType(name string) string {
	if !strings.HasSuffix(name, "?") {
		if strings.HasPrefix(name, "List[") {
			return "List"
		}
		if strings.HasPrefix(name, "Dict[") {
			return "Dict"
		}
	}
	switch name {
	case "List", "Dict", "Set", "String", "Int":
		return name
	}
	return "nonstream"
}

type resourceScan struct {
	a        *resourceAnalysis
	node     *effectNode
	locals   map[string]resourceValue
	assigned map[string]bool
	depth    int
}

func (a *resourceAnalysis) scan(n *effectNode, depth int) resourceCosts {
	if a.remaining <= 0 {
		return a.unknown(n.fn.decl.Name.At, "analysis_limit")
	}
	s := resourceScan{a: a, node: n, locals: map[string]resourceValue{}, assigned: map[string]bool{}, depth: depth}
	if !s.writes(n.fn.decl.Body, 0) {
		return a.unknown(n.fn.decl.Name.At, "analysis_limit")
	}
	for _, p := range n.fn.decl.Params {
		if !s.tick() {
			return a.unknown(p.At, "analysis_limit")
		}
		s.locals[p.Text] = resourceValue{}
	}
	for _, c := range n.fn.contracts {
		if !s.tick() {
			return a.unknown(n.fn.decl.Name.At, "analysis_limit")
		}
		// Use only directly audited outer collection/scalar contracts; a
		// nullable or more complex typed contract is intentionally unknown.
		typ := c.typedShapeLabel(c.kind)
		kind := resType(typ)
		p := n.fn.decl.Params[c.slot]
		v := resourceValue{kind: kind}
		if unit := resUnit(kind); unit != "" {
			if kind == "String" || n.effects&(effectSharedMutation|effectUnknown) == 0 {
				v.length = resLength(c.slot, p.Text, unit)
				v.stable = true
			}
		}
		s.bind(p.Text, v)
	}
	return s.block(n.fn.decl.Body, nil, 0)
}
func (s *resourceScan) reason(at token.Pos, code, op string) ResourceReason {
	return s.a.reason(at, code, op)
}
func (s *resourceScan) bind(name string, v resourceValue) {
	if name == "_" {
		return
	}
	if s.assigned[name] {
		v = resourceValue{}
	}
	if !v.stable && s.node.effects&(effectLocalMutation|effectSharedMutation|effectUnknown) != 0 {
		v.length = nil
	}
	s.locals[name] = v
}
func (s *resourceScan) tick() bool {
	if s.a.remaining <= 0 {
		return false
	}
	s.a.remaining--
	return true
}

// The assignment prepass must consume the same allowance as the main
// traversal; incomplete mutation facts cannot justify a symbolic bound.
func (s *resourceScan) writes(body []ast.Stmt, depth int) bool {
	if len(body) == 0 {
		return true
	}
	if depth > 64 {
		return false
	}
	for _, stmt := range body {
		if !s.tick() {
			return false
		}
		if stmt.Kind == "assign" && len(stmt.Names) > 0 {
			s.assigned[stmt.Names[0].Text] = true
		}
		if !s.writes(stmt.Body, depth+1) || !s.writes(stmt.Else, depth+1) {
			return false
		}
		if stmt.Match != nil && (!s.writes(stmt.Match.Success.Body, depth+1) || !s.writes(stmt.Match.Failure.Body, depth+1)) {
			return false
		}
		for _, arm := range stmt.Cases {
			if !s.tick() || !s.writes(arm.Body, depth+1) {
				return false
			}
		}
	}
	return true
}
func (s *resourceScan) block(body []ast.Stmt, names []token.Token, level int) resourceCosts {
	if level > 64 || len(names) > s.a.remaining {
		return s.a.unknown(s.node.fn.decl.Name.At, "analysis_limit")
	}
	introduced := make([]string, 0, len(names))
	bind := func(t token.Token, v resourceValue) {
		s.bind(t.Text, v)
		if t.Text != "_" {
			introduced = append(introduced, t.Text)
		}
	}
	for _, n := range names {
		if !s.tick() {
			return s.a.unknown(n.At, "analysis_limit")
		}
		bind(n, resourceValue{})
	}
	total := zeroResources()
	for _, stmt := range body {
		if !s.tick() {
			return total.combine("add", s.a.unknown(stmt.At, "analysis_limit"), s.reason(stmt.At, "analysis_limit", "block"))
		}
		v, c := s.expr(stmt.Value, 0)
		r := s.reason(stmt.At, "expression_limit", "statement")
		switch stmt.Kind {
		case "let":
			bind(stmt.Names[0], v)
		case "letTuple":
			for _, name := range stmt.Names {
				if !s.tick() {
					return total.combine("add", s.a.unknown(name.At, "analysis_limit"), r)
				}
				bind(name, resourceValue{})
			}
		case "indexAssign":
			recv, left := s.expr(stmt.Target.Args[0], 0)
			_, key := s.expr(stmt.Target.Args[1], 0)
			c = left.combine("add", key, r).combine("add", c, r)
			if stmt.Op == "" && recv.kind != "List" {
				c = c.combine("add", growth(resourceDict, resOne, r), r)
			}
		case "for":
			// A JSON item stream materializes nested collections while
			// consumed. Unknown iterables may be such a stream.
			if v.kind == "jsonstream" {
				bound := resKnown(resConst(uint64(jsonStreamByteLimit)))
				c.bounds[resourceList] = c.bounds[resourceList].combine("add", bound, r)
				c.bounds[resourceDict] = c.bounds[resourceDict].combine("add", bound, r)
			} else if v.kind == "" {
				u := resUnknown(s.reason(stmt.At, "stream_growth", "for"))
				c.bounds[resourceList] = c.bounds[resourceList].combine("add", u, r)
				c.bounds[resourceDict] = c.bounds[resourceDict].combine("add", u, r)
			}
			c = c.combine("add", s.block(stmt.Body, stmt.Names, level+1).repeat(v.length, s.reason(stmt.At, "unknown_iterations", "for")), r)
		case "forCondition":
			c = c.combine("add", s.block(stmt.Body, nil, level+1), r).repeat(nil, s.reason(stmt.At, "unknown_iterations", "condition_loop"))
		case "if":
			c = c.combine("add", s.block(stmt.Body, nil, level+1).combine("max", s.block(stmt.Else, nil, level+1), r), r)
		case "match":
			c = c.combine("add", s.block(stmt.Match.Success.Body, stmt.Match.Success.Names, level+1).combine("max", s.block(stmt.Match.Failure.Body, stmt.Match.Failure.Names, level+1), r), r)
		case "matchValue":
			arms := s.block(stmt.Else, nil, level+1)
			for _, arm := range stmt.Cases {
				if !s.tick() {
					arms = arms.combine("max", s.a.unknown(stmt.At, "analysis_limit"), r)
					break
				}
				for _, name := range arm.Names {
					if !s.tick() {
						return total.combine("add", s.a.unknown(name.At, "analysis_limit"), r)
					}
					s.bind(name.Text, resourceValue{})
				}
				_, guard := s.expr(arm.Guard, 0)
				for _, name := range arm.Names {
					delete(s.locals, name.Text)
				}
				c = c.combine("add", guard, r)
				arms = arms.combine("max", s.block(arm.Body, arm.Names, level+1), r)
			}
			c = c.combine("add", arms, r)
		case "ret", "expr", "assign", "break", "continue":
		default:
			c = c.combine("add", s.a.unknown(stmt.At, "unclassified_statement"), r)
		}
		total = total.combine("add", c, r)
	}
	for _, name := range introduced {
		delete(s.locals, name)
	}
	return total
}
func (s *resourceScan) expr(e *ast.Expr, depth int) (resourceValue, resourceCosts) {
	v := resourceValue{}
	c := zeroResources()
	if e == nil {
		return v, c
	}
	if depth > 128 || !s.tick() {
		return v, s.a.unknown(e.At, "analysis_limit")
	}
	if e.Kind == "closure" {
		return resourceValue{kind: "nonstream"}, c
	}
	// Every child needs at least one visit. Do not allocate scratch for
	// a suffix the remaining allowance cannot possibly inspect.
	if len(e.Args) > s.a.remaining {
		s.a.remaining = 0
		return v, s.a.unknown(e.At, "analysis_limit")
	}
	var localArgs [4]resourceValue
	args := localArgs[:0]
	if len(e.Args) <= len(localArgs) {
		args = localArgs[:len(e.Args)]
	} else {
		args = make([]resourceValue, len(e.Args))
	}
	reason := s.reason(e.At, "expression_limit", e.Kind)
	for i, x := range e.Args {
		if s.a.remaining <= 0 {
			return v, c.combine("add", s.a.unknown(e.At, "analysis_limit"), reason)
		}
		av, ac := s.expr(x, depth+1)
		args[i] = av
		c = c.combine("add", ac, reason)
	}
	switch e.Kind {
	case "identifier":
		v = s.locals[e.Text]
	case "integer":
		v.kind = "Int"
		var err error
		v.integer, err = strconv.ParseInt(e.Text, 10, 64)
		v.literalInt = err == nil
	case "unary":
		if len(args) == 1 && args[0].literalInt && (e.Text == "+" || e.Text == "-") {
			v = args[0]
			if e.Text == "-" {
				if v.integer == -1<<63 {
					v.literalInt = false
				} else {
					v.integer = -v.integer
				}
			}
		} else {
			v.kind = "nonstream"
		}
	case "string":
		v.kind = "String"
		v.stable = true
		if str, ok := e.StringValue.(string); ok {
			v.length = resConst(uint64(utf8.RuneCountInString(str)))
		}
	case "list", "dict", "set":
		n := uint64(len(args))
		kind := resourceList
		v.kind = "List"
		if e.Kind == "dict" {
			n /= 2
			kind = resourceDict
			v.kind = "Dict"
		}
		if e.Kind == "set" {
			kind = resourceSet
			v.kind = "Set"
		}
		v.length = resConst(n)
		c = c.combine("add", growth(kind, v.length, reason), reason)
	case "range", "halfOpenRange":
		v.kind = "range"
		v.stable = true
		a, b := args[0], args[1]
		if a.literalInt && b.literalInt {
			var n uint64
			if a.integer <= b.integer {
				n = uint64(b.integer) - uint64(a.integer)
			} else if e.Kind == "range" {
				n = uint64(a.integer) - uint64(b.integer)
			}
			if e.Kind == "range" {
				if n < maxResourceNumber {
					n++
				} else {
					n = maxResourceNumber + 1
				}
			}
			if n <= maxResourceNumber {
				v.length = resConst(n)
			}
		} else if e.Kind == "halfOpenRange" && a.literalInt && a.integer == 0 {
			v.length = b.intLength
		}
	case "call":
		call, ok := s.a.effects.resourceCalls[e]
		if !ok {
			return v, c.combine("add", s.a.unknown(e.At, "analysis_limit"), reason)
		}
		if call.callee.native != "" {
			v, n := s.native(call, args[1:], e.At)
			return v, c.combine("add", n, reason)
		}
		if target := call.callee.target; target != nil {
			actual := args[1:]
			if target.fn.decl.Receiver.Text != "" {
				actual = append([]resourceValue{{kind: "nonstream"}}, actual...)
			}
			n := s.a.analyze(target, s.depth+1, e.At).substitute(actual, s.reason(e.At, "unknown_argument_size", "call"))
			// Do not infer lengths from return contracts. A returned value
			// can still depend on arbitrary input or mutate through aliases.
			if target.fn.decl.Return != nil {
				v.kind = resType(target.fn.returnTypeLabelForResources())
			}
			return v, c.combine("add", n, reason)
		}
		return v, c.combine("add", s.a.unknown(e.At, "unresolved_call"), reason)
	case "binary", "membership", "tuple", "record", "enumVariant", "true", "false", "null", "float":
		v.kind = "nonstream"
	case "index", "member", "recordBase", "recordField", "typedJSONTarget", "typedJSONTypeOperand":
		// Unknown values/typed operands, but these nodes create no slots themselves.
	default:
		return v, c.combine("add", s.a.unknown(e.At, "unclassified_expression"), reason)
	}
	return v, c
}
func (f *function) returnTypeLabelForResources() string {
	if f.decl.Return == nil {
		return ""
	}
	return f.typedReturn.typedShapeLabel(f.decl.Return.Type.Text)
}
