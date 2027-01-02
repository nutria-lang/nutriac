package compiler

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

// A linked invariant failure is internal. Render repair metadata only when
// a boundary actually needs it, rather than retaining extra copies per run.
type recordInvariantFailure struct {
	record    string
	name      token.Token
	predicate *ast.Expr
}

type recordInvariantInfo struct {
	record, name, expression, declaration string
	truncated                             bool
}

const maxInvariantExpressionBytes = 4096

func (f recordInvariantFailure) info(m *machine, at token.Pos) *recordInvariantInfo {
	var b strings.Builder
	truncated := false
	write := func(s string) {
		n := min(len(s), maxInvariantExpressionBytes-b.Len())
		if n < len(s) {
			truncated = true
			for n > 0 && !utf8.RuneStart(s[n]) {
				n--
			}
		}
		m.charge(at, 1+(n+15)/16)
		b.WriteString(s[:n])
	}
	var render func(*ast.Expr, bool)
	render = func(e *ast.Expr, nested bool) {
		if truncated {
			return
		}
		m.step(at)
		switch e.Kind {
		case "member":
			render(e.Args[0], true)
			write(".")
			write(e.Text)
		case "unary":
			write(e.Text)
			render(e.Args[0], true)
		case "binary":
			if nested {
				write("(")
			}
			render(e.Args[0], true)
			write(" ")
			write(e.Text)
			write(" ")
			render(e.Args[1], true)
			if nested {
				write(")")
			}
		case "string":
			v := e.Text
			if len(v) > maxInvariantExpressionBytes {
				n := maxInvariantExpressionBytes
				for n > 0 && !utf8.RuneStart(v[n]) {
					n--
				}
				v = v[:n]
				// The bounded prefix is only repair context, not a
				// complete expression when the literal was truncated.
				m.charge(at, 1+(len(v)+15)/16)
				write(strconv.Quote(v))
				truncated = true
				return
			}
			m.charge(at, 1+(len(v)+15)/16)
			write(strconv.Quote(v))
		default:
			write(e.Text)
		}
	}
	render(f.predicate, false)
	m.charge(at, 1+(len(f.record)+len(f.name.Text)+len(f.name.At.File)+b.Len()+15)/16)
	return &recordInvariantInfo{record: f.record, name: strings.Clone(f.name.Text), expression: strings.Clone(b.String()),
		declaration: f.name.At.String(), truncated: truncated}
}

func (i *recordInvariantInfo) message() string {
	return "record invariant " + i.record + "." + i.name + " failed"
}
func (i *recordInvariantInfo) bytes() int {
	return len(i.record) + len(i.name) + len(i.expression) + len(i.declaration) + 64
}
