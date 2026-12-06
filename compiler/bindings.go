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
	visible := make(map[string]token.Pos)
	for _, param := range fn.decl.Params {
		if param.Text != "_" {
			visible[param.Text] = param.At
		}
	}
	checkExpr := func(root *ast.Expr) {
		if root == nil || m.diagnosticLimitReached() {
			return
		}
		// The parser can build long left-associated chains. Walk expression
		// nodes iteratively so validation doesn't recurse down those chains.
		pending := []*ast.Expr{root}
		for len(pending) != 0 && !m.diagnosticLimitReached() {
			last := len(pending) - 1
			e := pending[last]
			pending = pending[:last]
			if m.check != nil && e.Kind == "member" && len(e.Args) > 0 && e.Args[0].Kind == "identifier" {
				alias := e.Args[0].Text
				if imported, ok := fn.imports[alias]; ok {
					if _, shadowed := visible[alias]; !shadowed && !imported.partial {
						_, function := imported.funcs[e.Text]
						_, native := imported.native[e.Text]
						if !exported(e.Text) || (!function && !native) {
							m.report(&token.Diagnostic{At: e.At, Range: token.WordSpan(e.At, e.Text), Code: token.UndefinedName,
								Message: fmt.Sprintf("%s does not export %s", alias, e.Text)})
						}
					}
				}
			}
			if e.Kind == "identifier" {
				if e.Text == "_" {
					m.bindingError(e.At, "undefined name _ (discard cannot be read)")
					continue
				}
				_, local := visible[e.Text]
				_, imported := fn.imports[e.Text]
				_, function := fn.pkg.funcs[e.Text]
				_, builtin := core[e.Text]
				if !local && !imported && !function && !builtin {
					m.report(&token.Diagnostic{At: e.At, Range: token.WordSpan(e.At, e.Text), Code: token.UndefinedName,
						Message: fmt.Sprintf("undefined name %s", e.Text), Hint: nameHint(e.Text, visible, fn)})
				}
			}
			for i := len(e.Args) - 1; i >= 0; i-- {
				pending = append(pending, e.Args[i])
			}
		}
	}
	var checkBlock func([]ast.Stmt, []token.Token)
	checkBlock = func(stmts []ast.Stmt, bindings []token.Token) {
		var introduced []string
		bind := func(name token.Token) {
			if name.Text == "_" {
				return
			}
			if prior, exists := visible[name.Text]; exists {
				m.bindingError(name.At, "binding %q would shadow a visible local (declared at %d:%d); use a different name or assign with =", name.Text, prior.Line, prior.Column)
				return
			}
			visible[name.Text] = name.At
			introduced = append(introduced, name.Text)
		}
		for _, name := range bindings {
			bind(name)
		}
		for _, s := range stmts {
			if m.diagnosticLimitReached() {
				break
			}
			if s.Kind == "assign" && s.Names[0].Text != "_" {
				name := s.Names[0]
				if _, ok := visible[name.Text]; !ok {
					m.bindingError(name.At, "assignment to undeclared local %q; use let to declare it", name.Text)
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
			case "for":
				checkBlock(s.Body, s.Names)
			case "forCondition":
				checkBlock(s.Body, nil)
			}
		}
		for _, name := range introduced {
			delete(visible, name)
		}
	}
	checkBlock(fn.decl.Body, nil)
}
