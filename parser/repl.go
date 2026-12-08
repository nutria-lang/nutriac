package parser

import (
	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/lexer"
	"github.com/nutria-lang/nutriac/token"
)

// ParseREPLLine shares the language grammar and keeps positions relative to
// the input line. It intentionally accepts only a single simple operation.
func ParseREPLLine(file, src string) (stmt *ast.Stmt, spec *ast.Import, err error) {
	ts, err := lexer.Scan(file, src)
	if err != nil {
		return nil, nil, err
	}
	p := parser{ts: ts, repl: true}
	defer func() {
		if v := recover(); v != nil {
			d, ok := v.(*token.Diagnostic)
			if !ok {
				panic(v)
			}
			stmt, spec, err = nil, nil, d
		}
	}()
	p.sep()
	start := p.cur()
	switch start.Kind {
	case token.EOF:
		return nil, nil, nil
	case "import":
		p.read()
		if p.at("(") {
			p.unexpected(p.cur(), "the REPL accepts one import at a time")
		}
		i := p.importSpec()
		spec = &i
	case "fun", "pkg", "if", "match", "for", "ret", "break", "continue":
		p.unexpected(start, "the REPL accepts expressions, let, assignments, and single standard-library imports")
	default:
		s := p.statement()
		stmt = &s
	}
	p.sep()
	if !p.at(token.EOF) {
		p.unexpected(p.cur(), "the REPL accepts one operation per line")
	}
	return stmt, spec, nil
}
