//go:build nutria_experimental_record_invariants

package compiler

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

const recordInvariantsEnabled = true

const (
	maxInvariantNodes      = 512 // across all clauses in one declaration
	maxInvariantDepth      = 64
	maxInvariantPath       = 32
	maxInvariantName       = 64
	maxInvariantStaticWork = 4096
)

// Plans belong to their nominal record declaration. They are immutable once
// linking finishes, including in a shared prepared program.
type recordInvariantState struct {
	invariantDecls            []ast.RecordInvariant
	invariantImports          map[string]*module
	invariantAmbiguousImports map[string]bool
	invariants                []recordInvariant
}

type recordInvariant struct {
	name      token.Token
	predicate *invariantExpr
	declared  token.Pos
}

type invariantType struct {
	scalar string
	enum   *enumType
}

var invariantBool = invariantType{scalar: "Bool"}

type invariantField struct {
	record *recordType
	slot   int
}

type invariantExpr struct {
	typ         invariantType
	op          string
	left, right *invariantExpr
	path        []invariantField
	literal     any
}

func (r *recordType) captureInvariants(decl ast.Record, imports map[string]*module, ambiguousImports map[string]bool) {
	if len(decl.Invariants) == 0 {
		return
	}
	r.invariantDecls = decl.Invariants
	r.invariantImports = imports
	r.invariantAmbiguousImports = ambiguousImports
}

func (r *recordType) hasInvariants() bool {
	return r != nil && (len(r.invariantDecls) != 0 || len(r.invariants) != 0)
}

func (m *machine) finalizeRecordInvariants(pkg *module, files []*ast.Program) {
	// All record field contracts (including those declared in later files)
	// are linked before a path is resolved. Preserve declaration order.
	for _, file := range files {
		for _, decl := range file.Records {
			r := pkg.records[decl.Name.Text]
			if r == nil || r.name.At != decl.Name.At || len(r.invariantDecls) == 0 {
				continue
			}
			c := invariantCompiler{record: r, remaining: maxInvariantNodes}
			if m.check != nil {
				c.query = m.check.definition
			}
			names := make(map[string]bool, len(r.invariantDecls))
			for _, clause := range r.invariantDecls {
				if m.diagnosticLimitReached() {
					break
				}
				name := clause.Name
				if name.Text == "_" || len(name.Text) > maxInvariantName || names[name.Text] {
					m.report(&token.Diagnostic{At: name.At, Range: name.Span(), Code: token.InvalidRecordInvariant,
						Message: "invalid or duplicate invariant name " + r.updateLabel() + "." + name.Text})
					continue
				}
				names[name.Text] = true
				plan, err := c.compile(clause.Predicate, 0)
				if err == nil && plan.typ != invariantBool {
					err = fmt.Errorf("predicate must evaluate to Bool")
				}
				if err != nil {
					m.report(&token.Diagnostic{At: name.At, Range: name.Span(), Code: token.InvalidRecordInvariant,
						Message: fmt.Sprintf("%s.%s: %v", r.updateLabel(), name.Text, err)})
					continue
				}
				r.invariants = append(r.invariants, recordInvariant{name: name, predicate: plan, declared: invariantDeclarationPosition(m.root, name.At)})
			}
			r.invariantImports = nil
			r.invariantAmbiguousImports = nil
		}
	}
}

type invariantCompiler struct {
	record    *recordType
	remaining int
	query     *definitionQuery
}

func (c *invariantCompiler) compile(e *ast.Expr, depth int) (*invariantExpr, error) {
	c.remaining--
	if c.remaining < 0 || depth >= maxInvariantDepth {
		return nil, fmt.Errorf("invariant expression exceeds size or nesting limit")
	}
	if value, typ, ok := invariantScalarLiteral(e); ok {
		return &invariantExpr{typ: typ, op: "literal", literal: value}, nil
	}
	switch e.Kind {
	case "identifier", "member":
		return c.compilePath(e)
	case "unary":
		if e.Text != "!" {
			return nil, fmt.Errorf("only Boolean negation and signed numeric literals are permitted")
		}
		child, err := c.compile(e.Args[0], depth+1)
		if err != nil {
			return nil, err
		}
		if child.typ != invariantBool {
			return nil, fmt.Errorf("! requires Bool")
		}
		return &invariantExpr{typ: invariantBool, op: "!", left: child}, nil
	case "binary":
		switch e.Text {
		case "&&", "||", "==", "!=", "<", "<=", ">", ">=":
		default:
			return nil, fmt.Errorf("operator %s is not permitted in an invariant", e.Text)
		}
		left, err := c.compile(e.Args[0], depth+1)
		if err != nil {
			return nil, err
		}
		right, err := c.compile(e.Args[1], depth+1)
		if err != nil {
			return nil, err
		}
		if left.typ != right.typ {
			return nil, fmt.Errorf("%s requires operands of the same immutable type", e.Text)
		}
		switch e.Text {
		case "&&", "||":
			if left.typ != invariantBool {
				return nil, fmt.Errorf("%s requires Bool operands", e.Text)
			}
		case "<", "<=", ">", ">=":
			switch left.typ.scalar {
			case "Int", "Float", "String":
			default:
				return nil, fmt.Errorf("%s requires ordered scalar operands", e.Text)
			}
		}
		return &invariantExpr{typ: invariantBool, op: e.Text, left: left, right: right}, nil
	default:
		return nil, fmt.Errorf("only immutable field paths, scalar/enum literals, comparisons and Boolean expressions are permitted")
	}
}

// Signed numeric literals are syntax, not general arithmetic. In particular
// allow the usual spellings for MinInt64 without overflowing a negation.
func invariantScalarLiteral(e *ast.Expr) (any, invariantType, bool) {
	if e == nil {
		return nil, invariantType{}, false
	}
	sign := ""
	if e.Kind == "unary" && (e.Text == "-" || e.Text == "+") && len(e.Args) == 1 &&
		(e.Args[0].Kind == "integer" || e.Args[0].Kind == "float") {
		sign = e.Text
		e = e.Args[0]
	}
	switch e.Kind {
	case "integer":
		v, err := strconv.ParseInt(sign+e.Text, 10, 64)
		if err == nil {
			return v, invariantType{scalar: "Int"}, true
		}
	case "float":
		v, err := strconv.ParseFloat(sign+e.Text, 64)
		if err == nil && !math.IsInf(v, 0) && !math.IsNaN(v) {
			return v, invariantType{scalar: "Float"}, true
		}
	case "string":
		v, ok := e.StringValue.(string)
		if ok {
			return v, invariantType{scalar: "String"}, true
		}
	case "true":
		return true, invariantBool, true
	case "false":
		return false, invariantBool, true
	}
	return nil, invariantType{}, false
}

func (c *invariantCompiler) compilePath(e *ast.Expr) (*invariantExpr, error) {
	var names []string
	var positions []token.Pos
	query := c.query
	if query != nil && (c.record.pkg.partial || c.record.pkg.ambiguous[c.record.name.Text]) {
		query = nil
	}
	for e.Kind == "member" && len(e.Args) == 1 {
		if len(names) >= maxInvariantPath-1 {
			return nil, fmt.Errorf("invariant field path exceeds nesting limit")
		}
		names = append(names, e.Text)
		if query != nil {
			positions = append(positions, e.At)
		}
		e = e.Args[0]
	}
	if e.Kind != "identifier" {
		return nil, fmt.Errorf("invariants may only access fields and qualified enum literals")
	}
	names = append(names, e.Text)
	if query != nil {
		positions = append(positions, e.At)
	}
	for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
		names[i], names[j] = names[j], names[i]
		if query != nil {
			positions[i], positions[j] = positions[j], positions[i]
		}
	}
	c.remaining -= len(names) - 1
	if c.remaining < 0 {
		return nil, fmt.Errorf("invariant expression exceeds size limit")
	}
	r := c.record
	if _, field := r.slots[names[0]]; !field {
		// Fields take precedence over type names. Only the declaration's
		// own imports and declared enum constants may provide other names.
		var kind *enumType
		switch len(names) {
		case 2:
			if r.invariantImports[names[0]] == nil {
				kind = r.pkg.enums[names[0]]
			}
		case 3:
			if p := r.invariantImports[names[0]]; p != nil && exported(names[1]) {
				kind = p.enums[names[1]]
			}
		}
		if kind != nil {
			if value := kind.variants[names[len(names)-1]]; value != nil {
				if query != nil && !kind.pkg.partial && !kind.pkg.ambiguous[kind.name.Text] &&
					(len(names) != 3 || !r.invariantAmbiguousImports[names[0]]) {
					i := len(names) - 2
					query.link(positions[i], names[i], kind.name.At, nil)
					query.link(positions[i+1], names[i+1], value.name.At, nil)
				}
				return &invariantExpr{typ: invariantType{enum: kind}, op: "literal", literal: value}, nil
			}
		}
		return nil, fmt.Errorf("unknown invariant field or enum literal %s", strings.Join(names, "."))
	}
	path := make([]invariantField, 0, len(names))
	for i, name := range names {
		slot, ok := r.slots[name]
		if !ok {
			return nil, fmt.Errorf("unknown invariant field %s.%s", r.updateLabel(), name)
		}
		if query != nil {
			if recordEditorMemberKnown(r, name) {
				query.link(positions[i], name, r.fields[slot].Name.At, nil)
			} else {
				// An ambiguous receiver cannot prove any later member.
				query = nil
			}
		}
		path = append(path, invariantField{record: r, slot: slot})
		if i < len(names)-1 {
			r = r.fieldRecords[slot]
			if r == nil {
				return nil, fmt.Errorf("invariant paths require nonnullable declared record fields")
			}
			continue
		}
		if kind := r.fieldEnums[slot]; kind != nil {
			return &invariantExpr{typ: invariantType{enum: kind}, op: "field", path: path}, nil
		}
		switch name := r.fields[slot].Contract.Text; name {
		case "Int", "Float", "Bool", "String":
			return &invariantExpr{typ: invariantType{scalar: name}, op: "field", path: path}, nil
		default:
			return nil, fmt.Errorf("invariant field %s.%s must have an immutable scalar or enum contract", r.updateLabel(), r.fields[slot].Name.Text)
		}
	}
	panic("empty invariant path")
}

func (t invariantType) accepts(value any) bool {
	if t.enum != nil {
		v, ok := value.(*enumValue)
		return ok && v != nil && v.kind == t.enum
	}
	switch t.scalar {
	case "Int":
		_, ok := value.(int64)
		return ok
	case "Float":
		n, ok := value.(float64)
		return ok && !math.IsNaN(n) && !math.IsInf(n, 0)
	case "Bool":
		_, ok := value.(bool)
		return ok
	case "String":
		_, ok := value.(string)
		return ok
	}
	return false
}

// Runtime uses the private completed record. Static discovery uses only
// bounded, syntactically constant values (unknown is never a false proof).
type invariantEvaluation struct {
	machine    *machine
	at         token.Pos
	record     *recordValue
	fn         *function
	syntax     *ast.Expr
	remaining  int
	enumValues map[*ast.Expr]*enumValue
}

func (c *invariantEvaluation) charge(n int) bool {
	if c.machine != nil {
		c.machine.charge(c.at, n)
		return true
	}
	if n > c.remaining {
		return false
	}
	c.remaining -= n
	return true
}

func (c *invariantEvaluation) read(path []invariantField) (any, bool) {
	if !c.charge(len(path) - 1) {
		return nil, false
	}
	if c.record != nil {
		var v any = c.record
		for _, field := range path {
			r, ok := v.(*recordValue)
			if !ok || r == nil || r.kind != field.record || field.slot >= len(r.values) {
				return nil, false
			}
			v = r.values[field.slot]
		}
		return v, true
	}
	e := c.syntax
	for _, field := range path {
		e = c.literalField(e, field, 0)
		if e == nil {
			return nil, false
		}
	}
	// Numeric conversion scans the token and signed conversion may copy it.
	// Reserve proportional proof work before every parse, including signed
	// literals. Long tokens cannot be rescanned for a constant cost.
	numeric := e
	sign := 0
	if e.Kind == "unary" && (e.Text == "-" || e.Text == "+") && len(e.Args) == 1 {
		numeric = e.Args[0]
		sign = 1
	}
	if numeric.Kind == "integer" || numeric.Kind == "float" {
		if !c.charge((len(numeric.Text) + sign + 15) / 16) {
			return nil, false
		}
	}
	if v, _, ok := invariantScalarLiteral(e); ok {
		return v, true
	}
	// This table is populated only by successful lexical binding. A
	// runtime member access (including a shadowed enum name) is unknown.
	if v := c.enumValues[e]; v != nil {
		return v, true
	}
	return nil, false
}

// Resolve only actual literals of the same declaration. A dynamic base,
// variable or function remains unknown. Charge each visited literal field
// against the shared static budget to bound wide/spread-heavy cases.
func (c *invariantEvaluation) literalField(e *ast.Expr, field invariantField, depth int) *ast.Expr {
	if e == nil || e.Kind != "record" || len(e.Args) == 0 || depth > maxInvariantPath || !c.charge(1) {
		return nil
	}
	target := e.Args[0]
	pkg := c.fn.pkg
	if target.Kind == "member" && len(target.Args) == 1 && target.Args[0].Kind == "identifier" {
		pkg = c.fn.imports[target.Args[0].Text]
	} else if target.Kind != "identifier" {
		return nil
	}
	if pkg == nil || pkg.partial || pkg.ambiguous[target.Text] || pkg.records[target.Text] != field.record {
		return nil
	}
	name := field.record.fields[field.slot].Name.Text
	base, fields := recordLiteralParts(e)
	var found *ast.Expr
	for _, f := range fields {
		if !c.charge(1) {
			return nil
		}
		if f.Text == name {
			if found != nil {
				return nil
			}
			found = f.Args[0]
		}
	}
	if found != nil {
		return found
	}
	if base != nil {
		return c.literalField(base.Args[0], field, depth+1)
	}
	return nil
}

func (c *invariantEvaluation) eval(e *invariantExpr) (any, bool) {
	if !c.charge(1) {
		return nil, false
	}
	switch e.op {
	case "literal":
		return e.literal, true
	case "field":
		v, ok := c.read(e.path)
		return v, ok && e.typ.accepts(v)
	case "!":
		v, ok := c.eval(e.left)
		if !ok {
			return nil, false
		}
		return !v.(bool), true
	}
	x, ok := c.eval(e.left)
	if !ok {
		return nil, false
	}
	if e.op == "&&" && !x.(bool) {
		return false, true
	}
	if e.op == "||" && x.(bool) {
		return true, true
	}
	y, ok := c.eval(e.right)
	if !ok {
		return nil, false
	}
	if e.op == "&&" || e.op == "||" {
		return y, true
	}
	// Precharge a conservative bound on compared bytes, not a constant
	// charge for arbitrarily large strings. The comparison itself is one
	// ordinary scalar operation; short-circuited clauses pay nothing for
	// their skipped branch.
	if a, ok := x.(string); ok {
		b := y.(string)
		n := len(a)
		if len(b) < n {
			n = len(b)
		}
		if !c.charge((n + 15) / 16) {
			return nil, false
		}
	}
	return invariantCompare(e.op, x, y), true
}

func invariantCompare(op string, a, b any) bool {
	if op == "==" {
		return a == b
	}
	if op == "!=" {
		return a != b
	}
	var order int
	switch x := a.(type) {
	case int64:
		y := b.(int64)
		if x < y {
			order = -1
		} else if x > y {
			order = 1
		}
	case float64:
		y := b.(float64)
		if x < y {
			order = -1
		} else if x > y {
			order = 1
		}
	case string:
		order = strings.Compare(x, b.(string))
	default:
		panic("unlinked ordered invariant comparison")
	}
	switch op {
	case "<":
		return order < 0
	case "<=":
		return order <= 0
	case ">":
		return order > 0
	case ">=":
		return order >= 0
	}
	panic("unlinked invariant comparison")
}

func invariantViolation(kind *recordType, clause recordInvariant, e *ast.Expr) *token.Diagnostic {
	// Exact construction-site span and separate named declaration witness.
	return &token.Diagnostic{At: e.At, Range: e.Range, Code: token.RecordInvariantViolation,
		Message: "record invariant " + kind.updateLabel() + "." + clause.name.Text + " failed",
		Details: []string{"declared at " + clause.declared.String()}}
}

func (m *machine) enforceRecordInvariants(out *recordValue, e *ast.Expr) {
	if !out.kind.hasInvariants() {
		return
	}
	if len(out.kind.invariants) != len(out.kind.invariantDecls) {
		panic(&token.Diagnostic{At: e.At, Range: e.Range, Code: token.InvalidRecordInvariant, Message: "record invariants were not fully linked"})
	}
	ctx := invariantEvaluation{machine: m, at: e.At, record: out}
	for _, clause := range out.kind.invariants {
		v, ok := ctx.eval(clause.predicate)
		if !ok || v != true {
			panic(invariantViolation(out.kind, clause, e))
		}
	}
}

// Boundary values have completed all ordinary shape checks. The same
// metered immutable predicates govern strict and recoverable validation.
func (m *machine) visitInvariantFailures(out *recordValue, at token.Pos, visit func(recordInvariantFailure) bool) {
	if !out.kind.hasInvariants() {
		return
	}
	if len(out.kind.invariants) != len(out.kind.invariantDecls) {
		panic(&token.Diagnostic{At: at, Code: token.InvalidRecordInvariant, Message: "record invariants were not fully linked"})
	}
	ctx := invariantEvaluation{machine: m, at: at, record: out}
	for i, clause := range out.kind.invariants {
		if v, ok := ctx.eval(clause.predicate); !ok || v != true {
			if !visit(recordInvariantFailure{record: out.kind.updateLabel(), name: clause.name, predicate: out.kind.invariantDecls[i].Predicate, declared: clause.declared}) {
				return
			}
		}
	}
}

func (m *machine) checkRecordInvariants(fn *function, e *ast.Expr, kind *recordType) {
	if len(kind.invariants) == 0 {
		return
	}
	ctx := invariantEvaluation{fn: fn, syntax: e, remaining: maxInvariantStaticWork, enumValues: m.enumValues}
	for _, clause := range kind.invariants {
		v, known := ctx.eval(clause.predicate)
		if !known {
			// Runtime stops at the first violation. A later known-false
			// clause cannot determine that witness if an earlier clause
			// is unknown (including static budget exhaustion).
			return
		}
		if v == false {
			m.report(invariantViolation(kind, clause, e))
			return
		}
	}
}

// A completed same-kind base has already satisfied every invariant. Each
// predicate reads only immutable paths, so an override of an unrelated root
// field cannot invalidate that predicate. Inspect this bounded predicate tree
// without trying to infer the dynamic base's actual values.
func (c *invariantEvaluation) unchanged(e *invariantExpr, overrides map[int]bool) bool {
	if !c.charge(1) {
		return false
	}
	switch e.op {
	case "literal":
		return true
	case "field":
		return !overrides[e.path[0].slot]
	}
	return c.unchanged(e.left, overrides) && (e.right == nil || c.unchanged(e.right, overrides))
}

func (kind *recordType) invariantFailurePossible(fn *function, e *ast.Expr, enums map[*ast.Expr]*enumValue) bool {
	if !kind.hasInvariants() {
		return false
	}
	if len(kind.invariants) != len(kind.invariantDecls) {
		return true
	}
	ctx := invariantEvaluation{fn: fn, syntax: e, remaining: maxInvariantStaticWork, enumValues: enums}
	base, fields := recordLiteralParts(e)
	var overrides map[int]bool
	if base != nil {
		// Even a dynamically typed base must pass the exact nominal check
		// before the invariant can be encountered. Its possible spread
		// failure is still reported independently by the inspector.
		if !ctx.charge(len(fields)) {
			return true
		}
		overrides = make(map[int]bool, len(fields))
		for _, field := range fields {
			slot, ok := kind.slots[field.Text]
			if !ok || overrides[slot] {
				return true
			}
			overrides[slot] = true
		}
	}
	for _, clause := range kind.invariants {
		if base != nil && ctx.unchanged(clause.predicate, overrides) {
			continue
		}
		if v, known := ctx.eval(clause.predicate); !known || v != true {
			return true
		}
	}
	return false
}
