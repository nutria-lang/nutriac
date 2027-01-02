//go:build nutria_experimental_record_invariants

package parser

import (
	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

const recordInvariantSyntax = true

// "invariant" is contextual only when followed by a clause name. An
// existing field called invariant (including an untyped field) is ordinary.
func (p *parser) invariantIntroducer() bool {
	return p.at(token.Identifier) && p.cur().Text == "invariant" && p.peek(token.Identifier)
}

func (p *parser) invariantRecordDecl(out ast.Record) ast.Record {
	p.markLast(RecordBrace)
	p.nl()
	var missingComma *token.Token
	for !p.eat("}") {
		if p.invariantIntroducer() {
			start := p.read()
			if len(out.Invariants) >= 32 {
				p.unexpected(start, "record invariant clause limit exceeded (32)")
			}
			name := p.need(token.Identifier)
			p.need(":")
			p.nl()
			expr := p.delimitedExpr()
			out.Invariants = append(out.Invariants, ast.RecordInvariant{Name: name, Predicate: expr})
		} else {
			if len(out.Invariants) != 0 {
				p.unexpected(p.cur(), "record fields must precede invariant clauses")
			}
			field := ast.Field{Name: p.need(token.Identifier)}
			if p.eat(":") {
				p.nl()
				field.Contract = p.contractName()
			}
			out.Fields = append(out.Fields, field)
		}
		lineBreak := p.at(token.NL)
		p.nl()
		if p.at("}") {
			continue
		}
		if p.eat(",") {
			p.nl()
			continue
		}
		if !lineBreak {
			p.need(",")
		}
		// In an invariant-bearing declaration, line breaks can separate
		// fields and clauses. Preserve the legacy comma rule for all
		// other declarations, even in the experimental build.
		if len(out.Invariants) == 0 && !p.invariantIntroducer() && missingComma == nil {
			t := p.cur()
			missingComma = &t
		}
	}
	if len(out.Invariants) == 0 && missingComma != nil {
		p.unexpected(*missingComma, "expected , between record fields")
	}
	p.markLast(RecordBrace)
	return out
}
