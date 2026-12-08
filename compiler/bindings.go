package compiler

import (
	"fmt"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

// Validate lexical names after registration of all functions and imports, but
// before any entry code runs. This checks bindings, not runtime value types
// or dynamically selected members.
func (m *machine) validateBindings(fn *function) {
	m.validateBindingsIn(fn, nil)
}

func (m *machine) validateBindingsIn(fn *function, visible map[string]token.Pos) {
	var query *definitionQuery
	if m.check != nil {
		query = m.check.definition
	}
	if query != nil && (fn.decl.Name.At.File != query.file || int32(fn.decl.Name.At.Line) > query.at.Line) {
		return
	}
	if visible == nil {
		visible = make(map[string]token.Pos)
	}
	var ambiguous map[string]int
	if query != nil {
		ambiguous = make(map[string]int)
	}
	for _, param := range fn.decl.Params {
		if param.Text != "_" {
			if _, duplicate := visible[param.Text]; query != nil && duplicate {
				ambiguous[param.Text]++
			}
			visible[param.Text] = param.At
		}
	}
	type captureScope struct {
		plan *closurePlan
		seen map[string]bool
	}
	var scopes []captureScope
	// A zero owner is an ordinary function local. Positive owners are
	// lexical closure depths, independent of runtime invocation.
	var owners map[string]int
	var checkBlock func([]ast.Stmt, []token.Token)
	stop := func() bool { return query == nil && m.diagnosticLimitReached() }
	checkExpr := func(root *ast.Expr) {
		if root == nil || stop() {
			return
		}
		// The parser can build long left-associated chains. Walk expression
		// nodes iteratively so validation doesn't recurse down those chains.
		pending := []*ast.Expr{root}
		for len(pending) != 0 && !stop() {
			last := len(pending) - 1
			e := pending[last]
			pending = pending[:last]
			if e.Kind == "closure" {
				template := m.newFunction(*e.Lambda, fn.pkg, fn.imports, fn.ambiguousImports)
				template.anonymous = true
				scope := captureScope{}
				if m.check == nil {
					if m.closures == nil {
						m.closures = make(map[*ast.Expr]*closurePlan)
					}
					scope.plan = &closurePlan{fn: template}
					scope.seen = make(map[string]bool)
					m.closures[e] = scope.plan
				}
				if owners == nil {
					owners = make(map[string]int)
				}
				scopes = append(scopes, scope)
				checkBlock(e.Lambda.Body, e.Lambda.Params)
				scopes = scopes[:len(scopes)-1]
				continue
			}
			if query != nil && query.completion != nil && e.Text == completionMarker &&
				e.At.Point() == query.at {
				query.completion.capture(e, fn, visible, ambiguous)
				return
			}
			if m.check != nil && e.Kind == "member" && len(e.Args) > 0 && e.Args[0].Kind == "identifier" {
				alias := e.Args[0].Text
				if imported, ok := fn.imports[alias]; ok {
					if _, shadowed := visible[alias]; !shadowed {
						target := imported.funcs[e.Text]
						if query != nil {
							if target != nil && exported(e.Text) && !fn.ambiguousImports[alias] && !imported.ambiguous[e.Text] {
								query.link(e.At, e.Text, target.decl.Name.At, &target.decl)
							}
						} else if !imported.partial {
							_, native := imported.native[e.Text]
							if !exported(e.Text) || (target == nil && !native) {
								m.report(&token.Diagnostic{At: e.At, Range: token.WordSpan(e.At, e.Text), Code: token.UndefinedName,
									Message: fmt.Sprintf("%s does not export %s", alias, e.Text)})
							}
						}
					}
				}
			}
			if e.Kind == "identifier" {
				if e.Text == "_" {
					m.bindingError(e.At, "undefined name _ (discard cannot be read)")
					continue
				}
				declaration, local := visible[e.Text]
				if local && m.check == nil && len(scopes) > 0 {
					// Intermediate closures carry scalars needed to create a
					// nested closure, even when they do not read them directly.
					for i := len(scopes) - 1; i >= owners[e.Text]; i-- {
						scope := &scopes[i]
						if scope.seen[e.Text] {
							break
						}
						scope.seen[e.Text] = true
						scope.plan.names = append(scope.plan.names, captureRef{name: e.Text, at: e.At})
					}
				}
				_, imported := fn.imports[e.Text]
				function := fn.pkg.funcs[e.Text]
				_, builtin := core[e.Text]
				if query != nil {
					if local && ambiguous[e.Text] == 0 {
						query.link(e.At, e.Text, declaration, nil)
					} else if !local && !imported && function != nil && !fn.pkg.ambiguous[e.Text] {
						query.link(e.At, e.Text, function.decl.Name.At, &function.decl)
					}
				} else if !local && !imported && function == nil && !builtin {
					m.report(&token.Diagnostic{At: e.At, Range: token.WordSpan(e.At, e.Text), Code: token.UndefinedName,
						Message: fmt.Sprintf("undefined name %s", e.Text), Hint: nameHint(e.Text, visible, fn)})
				}
			}
			for i := len(e.Args) - 1; i >= 0; i-- {
				pending = append(pending, e.Args[i])
			}
		}
	}
	checkBlock = func(stmts []ast.Stmt, bindings []token.Token) {
		var introduced, invalidated []string
		bind := func(name token.Token) {
			if name.Text == "_" {
				return
			}
			if prior, exists := visible[name.Text]; exists {
				if query != nil {
					ambiguous[name.Text]++
					invalidated = append(invalidated, name.Text)
				}
				m.bindingError(name.At, "binding %q would shadow a visible local (declared at %d:%d); use a different name or assign with =", name.Text, prior.Line, prior.Column)
				return
			}
			visible[name.Text] = name.At
			if len(scopes) != 0 {
				owners[name.Text] = len(scopes)
			}
			introduced = append(introduced, name.Text)
		}
		for _, name := range bindings {
			bind(name)
		}
		for _, s := range stmts {
			if stop() {
				break
			}
			if s.Kind == "assign" && s.Names[0].Text != "_" {
				name := s.Names[0]
				if declaration, ok := visible[name.Text]; !ok {
					if s.Op != "" {
						m.report(&token.Diagnostic{At: name.At, Range: name.Span(), Code: token.UndefinedName,
							Message: fmt.Sprintf("compound assignment to undeclared local %q; use let to declare it", name.Text)})
					} else {
						m.bindingError(name.At, "assignment to undeclared local %q; use let to declare it", name.Text)
					}
				} else if owners[name.Text] < len(scopes) {
					m.report(&token.Diagnostic{At: name.At, Range: name.Span(), Code: token.InvalidCapture,
						Message: fmt.Sprintf("captured name %q is read-only", name.Text),
						Hint:    "Declare a new local if you need a mutable copy."})
				} else if query != nil && ambiguous[name.Text] == 0 {
					query.link(name.At, name.Text, declaration, nil)
				}
			}
			checkExpr(s.Target)
			checkExpr(s.Value)
			switch s.Kind {
			case "let":
				bind(s.Names[0])
			case "if":
				checkBlock(s.Body, nil)
				checkBlock(s.Else, nil)
			case "match":
				checkBlock(s.Match.Success.Body, s.Match.Success.Names)
				checkBlock(s.Match.Failure.Body, s.Match.Failure.Names)
			case "matchValue":
				m.validateCases(s.Cases)
				for _, arm := range s.Cases {
					if stop() {
						break
					}
					checkBlock(arm.Body, arm.Names)
				}
				checkBlock(s.Else, nil)
			case "for":
				checkBlock(s.Body, s.Names)
			case "forCondition":
				checkBlock(s.Body, nil)
			}
		}
		for _, name := range introduced {
			delete(visible, name)
			delete(owners, name)
		}
		for _, name := range invalidated {
			ambiguous[name]--
		}
	}
	checkBlock(fn.decl.Body, nil)
}
