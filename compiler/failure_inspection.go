package compiler

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

// Failure summaries describe possible encounters, not escaping Results,
// authority, or proofs of infallibility. Codes and categories are independent
// of the old effect bits, which still control execution eligibility.
type FailureSite struct {
	File      string `json:"file"`
	Line      int    `json:"line"`
	Column    int    `json:"column"`
	Operation string `json:"operation"`
}
type FailureFinding struct {
	Category         string        `json:"category"`
	Code             string        `json:"code,omitempty"`
	Origin           FailureSite   `json:"origin"`
	Calls            []FailureSite `json:"calls,omitempty"`
	WitnessTruncated bool          `json:"witness_truncated,omitempty"`
}
type FailureChannel struct {
	Findings  []FailureFinding `json:"findings"`
	Complete  bool             `json:"complete"`
	Truncated bool             `json:"truncated,omitempty"`
}
type FailureSummary struct {
	Recoverable FailureChannel `json:"recoverable"`
	Fatal       FailureChannel `json:"fatal"`
}

// These apply to every invocation, not a claim about particular paths or
// an evaluation of the active runner's resource policy.
type ExecutionFailureConstraints struct {
	Categories []string `json:"categories"`
}

func executionFailureConstraints() *ExecutionFailureConstraints {
	return &ExecutionFailureConstraints{Categories: []string{"cancellation", "resource_limit"}}
}

const (
	failureMaxIdentities = 64 // per channel, per function
	failureMaxCalls      = 8
	failureRecoverable   = uint8(1)
	failureFatal         = uint8(2)
	failureBoth          = failureRecoverable | failureFatal
)

type failureKey struct {
	channel        uint8
	category, code string
}
type failureCall struct {
	caller *effectNode
	site   FailureSite
}
type failureNode struct {
	findings              map[failureKey]FailureFinding
	order                 []failureKey
	counts                [2]int
	callers               []failureCall
	incomplete, truncated uint8
}
type nativeFailureContract struct {
	Codes           []string `json:"recoverable_codes"`
	Complete        bool     `json:"recoverable_complete"`
	Argument        *int     `json:"recoverable_code_argument_index"`
	FatalCategories []string `json:"fatal_categories"`
	FatalCodes      []string `json:"fatal_codes"`
	result          bool     // from the audited signature, independent of recoverable codes
	argumentRule    string   // audited count bounds and diagnostic, not inferred from signature
}
type failureDiscovery struct {
	root      string
	embedded  bool
	nodes     map[*effectNode]*failureNode
	contracts map[string]*nativeFailureContract
	files     map[string]string
}

func newFailureDiscovery(root string, embedded bool) *failureDiscovery {
	// Initialize from the public inspection path, never from the scanner:
	// standardPackages itself indirectly depends on parallel proof scanning.
	nativeFailureCache.once.Do(func() {
		nativeFailureCache.paths = map[string]string{"core": "builtin"}
		for _, p := range standardPackages {
			nativeFailureCache.paths[docPackageName(p.path)] = p.path
		}
		nativeFailureCache.contracts = make(map[string]*nativeFailureContract)
	})
	return &failureDiscovery{root: root, embedded: embedded, nodes: make(map[*effectNode]*failureNode), contracts: make(map[string]*nativeFailureContract), files: make(map[string]string)}
}
func (d *failureDiscovery) node(n *effectNode) *failureNode {
	f := d.nodes[n]
	if f == nil {
		f = &failureNode{}
		d.nodes[n] = f
	}
	return f
}
func (d *failureDiscovery) site(at token.Pos, operation string) FailureSite {
	file, ok := d.files[at.File]
	if !ok {
		file = at.File
		if d.root != "" {
			if rel, err := filepath.Rel(d.root, file); err == nil {
				file = rel
			}
		}
		file = filepath.ToSlash(file)
		d.files[at.File] = file
	}
	return FailureSite{File: file, Line: at.Line, Column: at.Column, Operation: operation}
}
func (f *failureNode) add(k failureKey, v FailureFinding) bool {
	if _, ok := f.findings[k]; ok {
		return false
	}
	if f.counts[k.channel-1] >= failureMaxIdentities {
		// channel is a bit but the two accepted values are 1 and 2.
		f.incomplete |= k.channel
		f.truncated |= k.channel
		return false
	}
	if f.findings == nil {
		f.findings = make(map[failureKey]FailureFinding)
	}
	f.findings[k] = v
	f.order = append(f.order, k)
	f.counts[k.channel-1]++
	return true
}
func (d *failureDiscovery) record(n *effectNode, channel uint8, category, code string, at token.Pos, op string) {
	k := failureKey{channel: channel, category: category, code: code}
	d.node(n).add(k, FailureFinding{Category: category, Code: code, Origin: d.site(at, op)})
}
func (d *failureDiscovery) unknown(n *effectNode, channel uint8, at token.Pos, op string) {
	f := d.node(n)
	f.incomplete |= channel
	for _, c := range []uint8{failureRecoverable, failureFatal} {
		if channel&c != 0 {
			d.record(n, c, "unknown", "", at, op)
		}
	}
}
func (d *failureDiscovery) edge(callee, caller *effectNode, at token.Pos) {
	d.node(callee).callers = append(d.node(callee).callers, failureCall{caller: caller, site: d.site(at, "call")})
}

// Visit direct facts in deterministic source scan order, then breadth-first
// reverse edges. First discovery picks a shortest witness; each identity
// propagates at most once per node, even inside a recursive component.
// The witness prefix and origin survive long paths without retaining an
// unbounded call chain. Incomplete/truncated flags are propagated separately
// so a full identity table cannot hide uncertainty from callers.
func (d *failureDiscovery) propagate(nodes []*effectNode) {
	type work struct {
		n   *effectNode
		key failureKey
	}
	var queue []work
	for _, n := range nodes {
		if f := d.nodes[n]; f != nil {
			for _, k := range f.order {
				queue = append(queue, work{n, k})
			}
		}
	}
	for i := 0; i < len(queue); i++ {
		w := queue[i]
		from := d.nodes[w.n]
		v := from.findings[w.key]
		for _, edge := range from.callers {
			to := d.node(edge.caller)
			if _, exists := to.findings[w.key]; exists {
				continue
			}
			if to.counts[w.key.channel-1] >= failureMaxIdentities {
				to.incomplete |= w.key.channel
				to.truncated |= w.key.channel
				continue
			}
			next := v
			n := len(v.Calls)
			if n >= failureMaxCalls {
				n = failureMaxCalls - 1
				next.WitnessTruncated = true
			}
			next.Calls = make([]FailureSite, n+1)
			next.Calls[0] = edge.site
			copy(next.Calls[1:], v.Calls[:n])
			if to.add(w.key, next) {
				queue = append(queue, work{edge.caller, w.key})
			}
		}
	}
	// At most four new flag bits per node; no recursion or map iteration.
	var flags []*effectNode
	for _, n := range nodes {
		if f := d.nodes[n]; f != nil && (f.incomplete != 0 || f.truncated != 0) {
			flags = append(flags, n)
		}
	}
	for i := 0; i < len(flags); i++ {
		f := d.nodes[flags[i]]
		for _, edge := range f.callers {
			to := d.node(edge.caller)
			inc, trunc := to.incomplete|f.incomplete, to.truncated|f.truncated
			if inc != to.incomplete || trunc != to.truncated {
				to.incomplete, to.truncated = inc, trunc
				flags = append(flags, edge.caller)
			}
		}
	}
}
func (d *failureDiscovery) summary(n *effectNode) *FailureSummary {
	s := &FailureSummary{Recoverable: FailureChannel{Complete: true, Findings: []FailureFinding{}}, Fatal: FailureChannel{Complete: true, Findings: []FailureFinding{}}}
	if f := d.nodes[n]; f != nil {
		s.Recoverable.Complete = f.incomplete&failureRecoverable == 0
		s.Fatal.Complete = f.incomplete&failureFatal == 0
		s.Recoverable.Truncated = f.truncated&failureRecoverable != 0
		s.Fatal.Truncated = f.truncated&failureFatal != 0
		s.Recoverable.Findings = make([]FailureFinding, 0, f.counts[failureRecoverable-1])
		s.Fatal.Findings = make([]FailureFinding, 0, f.counts[failureFatal-1])
		for _, k := range f.order {
			c := &s.Fatal
			if k.channel == failureRecoverable {
				c = &s.Recoverable
			}
			c.Findings = append(c.Findings, f.findings[k])
		}
	}
	for _, c := range []*FailureChannel{&s.Recoverable, &s.Fatal} {
		sort.Slice(c.Findings, func(i, j int) bool {
			a, b := c.Findings[i], c.Findings[j]
			if a.Category != b.Category {
				return a.Category < b.Category
			}
			return a.Code < b.Code
		})
	}
	return s
}

func cloneFailureSummary(s *FailureSummary) *FailureSummary {
	if s == nil {
		return nil
	}
	out := *s
	for _, c := range []*FailureChannel{&out.Recoverable, &out.Fatal} {
		c.Findings = slices.Clone(c.Findings)
		for i := range c.Findings {
			c.Findings[i].Calls = slices.Clone(c.Findings[i].Calls)
		}
	}
	return &out
}

// Only successful decodes of the finite installed documentation catalog enter
// this process cache. It contains no source positions, runner state, or host
// contracts. Published values are read-only; the per-inspection memo avoids
// repeated synchronization and keeps misses local.
var nativeFailureCache struct {
	sync.Mutex
	once      sync.Once
	paths     map[string]string
	contracts map[string]*nativeFailureContract
}

func (d *failureDiscovery) contract(key string) *nativeFailureContract {
	if c, ok := d.contracts[key]; ok {
		return c
	}
	c := installedFailureContract(key)
	d.contracts[key] = c
	return c
}

func installedFailureContract(key string) *nativeFailureContract {
	nativeFailureCache.Lock()
	defer nativeFailureCache.Unlock()
	if c := nativeFailureCache.contracts[key]; c != nil {
		return c
	}
	module, name, ok := strings.Cut(key, ".")
	if !ok {
		return nil
	}

	path := nativeFailureCache.paths[module]
	if path == "" {
		return nil
	}
	_, section := docSection(standardDocs, path)
	signature, _, rule, raw, ok := docExportLine(section, path, name, "(")
	if !ok || raw == "" {
		return nil
	}
	var info struct {
		Failures *nativeFailureContract `json:"failures"`
	}
	if json.Unmarshal([]byte(raw), &info) != nil {
		return nil
	}
	c := info.Failures
	if c != nil {
		c.result = strings.HasSuffix(signature, ") Result")
		c.argumentRule = rule
		nativeFailureCache.contracts[key] = c
	}
	return c
}

// Delimited constant groups avoid a large set of emitted string comparison
// branches in both release binaries. Match exact codes only.
type failureCategoryGroup struct{ category, codes string }

func failureCategory(groups []failureCategoryGroup, code string) string {
	if code == "" || strings.Contains(code, "|") {
		return "unknown"
	}
	key := "|" + code + "|"
	for _, g := range groups {
		if strings.Contains(g.codes, key) {
			return g.category
		}
	}
	return "unknown"
}

var recoverableFailureGroups = [...]failureCategoryGroup{
	{"parse", "|invalid_integer|invalid_float|invalid_json|invalid_jsonpath|invalid_pattern|invalid_timestamp|"},
	{"absent_data", "|not_found|empty_list|"},
	{"bounds", "|out_of_range|timestamp_out_of_range|"},
	{"resource_limit", "|response_too_large|timestamp_too_long|"},
	{"external_operation", "|io_error|http_status|redirect|request_failed|timeout|already_exists|"},
	{"contract", "|invalid_json_shape|invalid_json_value|invalid_shape|"},
	{"invalid_input", "|invalid_code_point|invalid_code_point_count|invalid_rule|invalid_url|invalid_utf8|offset_zone_mismatch|unknown_time_zone|unsupported_annotation|unsupported_leap_second|unsupported_precision|"},
}

func recoverableFailureCategory(code string) string {
	return failureCategory(recoverableFailureGroups[:], code)
}

// Known codes are never inferred from text. The categories are stable
// groupings; descriptor categories without an exact code remain separate.
var fatalFailureGroups = [...]failureCategoryGroup{
	{"contract", "|" + token.ContractMismatch + "|" + token.ReturnContractMismatch + "|" + token.InvalidJSONShape + "|" + token.InvalidJSONTarget + "|"},
	{"bounds", "|" + token.IndexBounds + "|"},
	{"invalid_value", "|" + token.DivisionByZero + "|" + token.InvalidArithmeticOperands + "|" + token.InvalidBitwise + "|" + token.UnknownRecordMember + "|" + token.RecordUpdateBase + "|"},
	{"argument", "|" + token.ArgumentCount + "|" + token.InvalidValueType + "|"},
	{"capability_denial", "|" + token.NetworkDenied + "|" + token.EmbeddedDenied + "|" + token.FileReadDenied + "|" + token.FileCreateDenied + "|" + token.ClockDenied + "|"},
	{"parse", "|" + token.InvalidRegex + "|" + token.InvalidGlob + "|" + token.InvalidJSONDocument + "|" + token.InvalidDatetime + "|"},
	{"invalid_input", "|" + token.NumericConversion + "|" + token.InvalidClosure + "|" + token.InvalidRepeat + "|" + token.InvalidRandom + "|" + token.InvalidSplit + "|" + token.InvalidTrimSpace + "|" + token.InvalidJoin + "|" + token.InvalidStdin + "|" + token.InvalidTextMatch + "|" + token.InvalidEnvLookup + "|" + token.InvalidTextReplace + "|" + token.InvalidTextFormat + "|" + token.InvalidCodePoint + "|" + token.InvalidResultCode + "|"},
	{"result_state", "|" + token.DiscardedResult + "|" + token.ResultComparison + "|"},
	{"assertion", "|" + token.TestAssertion + "|"},
	{"resource_limit", "|" + token.JSONDocumentLimit + "|" + token.StepLimit + "|" + token.EmbeddedStepLimit + "|"},
	{"absent_data", "|" + token.EmbeddedNotFound + "|"},
	{"program_failure", "|" + token.EmbeddedRuntime + "|" + token.ProgramFailure + "|"},
	{"runtime_availability", "|" + token.MissingHTTPFixture + "|"},
}

func fatalFailureCategory(code string) string {
	if ExperimentalResourceRuntimeAvailable {
		switch code {
		case token.ResourceLimit:
			return "resource_limit"
		case token.ResourceUnsupported:
			return "runtime_availability"
		}
	}
	if recordInvariantsEnabled && code == token.RecordInvariantViolation {
		return "contract"
	}
	return failureCategory(fatalFailureGroups[:], code)
}

// A boundary rejects only a statically resolved, provably invalid count.
// Unknown arities and runtime-dependent values remain conservative.
type failureCallBoundary struct {
	rejected, result, arityKnown bool
	code                         string
}

func (s *effectScanner) callBoundary(c effectValue, e *ast.Expr) (b failureCallBoundary) {
	actual := len(e.Args) - 1
	if c.target != nil {
		decl := c.target.fn.decl
		expected := len(decl.Params)
		if decl.Receiver.Text != "" && e.Args[0].Kind == "member" {
			expected--
		}
		b.arityKnown = true
		b.rejected = expected != actual
		b.code = token.ArgumentCount
		b.result = decl.Return != nil && decl.Return.Type.Text == "Result"
	} else if c.native != "" {
		if expected, ok := s.a.programHostArity(c.native); programEffectExperiment && ok {
			b.rejected, b.result, b.arityKnown, b.code = expected != actual, true, true, token.ArgumentCount
		} else if contract := s.a.failures.contract(c.native); contract != nil {
			b.result = contract.result
			if r, ok := decodeNativeRule(contract.argumentRule); ok {
				b.arityKnown = true
				b.rejected = actual < r.min || r.max >= 0 && actual > r.max
				if b.rejected {
					b.code = nativeCode(r.countCode)
				}
			}
		}
	}
	return b
}

// Reject at the enclosing call site, preserving the runner's uncoded
// diagnostic convention and all argument expressions.
func (d *failureDiscovery) rejectedCall(n *effectNode, at token.Pos, code, category, operation string) {
	if code == "" && d.embedded {
		code = token.EmbeddedRuntime
	}
	if code != "" {
		category = fatalFailureCategory(code)
	}
	d.record(n, failureFatal, category, code, at, operation)
}

func (d *failureDiscovery) native(n *effectNode, key string, e *ast.Expr, host, arityKnown bool) {
	if programEffectExperiment && host {
		d.unknown(n, failureRecoverable, e.At, key)
		for _, code := range []string{token.EmbeddedDenied, token.EmbeddedRuntime, token.ArgumentCount} {
			if arityKnown && code == token.ArgumentCount {
				continue
			}
			d.record(n, failureFatal, fatalFailureCategory(code), code, e.At, key)
		}
		d.record(n, failureFatal, "resource_limit", "", e.At, key)
		d.node(n).incomplete |= failureFatal
		return
	}
	c := d.contract(key)
	if c == nil {
		d.unknown(n, failureBoth, e.At, key)
		return
	}
	for _, code := range c.Codes {
		d.record(n, failureRecoverable, recoverableFailureCategory(code), code, e.At, key)
	}
	complete := c.Complete
	if c.Argument != nil {
		i := *c.Argument + 1
		if i < len(e.Args) && i > 0 && e.Args[i].Kind == "string" && validResultCode(e.Args[i].Text) {
			d.record(n, failureRecoverable, "domain", e.Args[i].Text, e.At, key)
			// Only the audited constructor has this literal-code relation.
			if key == "result.Failure" {
				complete = true
			}
		}
	}
	if !complete {
		d.unknown(n, failureRecoverable, e.At, key)
	}
	for _, category := range c.FatalCategories {
		d.record(n, failureFatal, category, "", e.At, key)
	}
	for _, code := range c.FatalCodes {
		// The source catalog spans runners; only advertise witnesses possible
		// in this ordinary program runner. Keep shared network/clock codes.
		switch code {
		case token.ArgumentCount:
			// The boundary already proved that this count is accepted.
			// Keep other codes: argument type checks remain runtime-dependent.
			if arityKnown {
				continue
			}
		case token.EmbeddedDenied, token.EmbeddedNotFound:
			if !d.embedded {
				continue
			}
		case token.FileReadDenied, token.FileCreateDenied:
			if d.embedded {
				continue
			}
		case token.MissingHTTPFixture:
			// Only test execution can consult the HTTP fixture table.
			continue
		}
		d.record(n, failureFatal, fatalFailureCategory(code), code, e.At, key)
	}
	// #117 documents fatal examples, not a closed enumeration.
	d.node(n).incomplete |= failureFatal
}
func (d *failureDiscovery) intrinsic(n *effectNode, kind, op string, at token.Pos) {
	// These are witnesses of possible diagnostic paths, never assertions
	// about dynamic types or that the particular branch will be executed.
	var codes []string
	switch kind {
	case "parameter_contract":
		codes = []string{token.ContractMismatch}
	case "return_contract":
		codes = []string{token.ReturnContractMismatch}
	case "record_contract":
		codes = []string{token.ContractMismatch}
	case "record_spread":
		codes = []string{token.RecordUpdateBase}
	case "index":
		codes = []string{token.IndexBounds}
	case "indexAssign":
		codes = []string{token.IndexBounds}
		fallthrough
	case "binary", "assign":
		switch op {
		case "/", "%":
			codes = append(codes, token.DivisionByZero, token.InvalidArithmeticOperands)
		case "+", "-", "*":
			codes = append(codes, token.InvalidArithmeticOperands)
		case "==", "!=":
			codes = append(codes, token.ResultComparison)
		case "&", "|", "^", "<<", ">>":
			codes = append(codes, token.InvalidBitwise)
		}
	case "closure", "closure_return":
		codes = []string{token.InvalidClosure}
	case "result_discard":
		codes = []string{token.DiscardedResult}
	}
	operation := kind
	if op != "" && (kind == "binary" || kind == "unary" || kind == "assign" || kind == "indexAssign") {
		operation += " " + op
	}
	for _, code := range codes {
		category := fatalFailureCategory(code)
		if d.embedded && code == token.DivisionByZero {
			code = token.EmbeddedRuntime
		}
		d.record(n, failureFatal, category, code, at, operation)
	}
	// The scanner intentionally overapproximates and many runtime failures
	// still have generic diagnostics. Retain an explicit unknown on sites
	// without classified codes, and never claim exhaustive intrinsic codes.
	if len(codes) == 0 {
		d.unknown(n, failureFatal, at, operation)
	} else {
		d.node(n).incomplete |= failureFatal
	}
}
