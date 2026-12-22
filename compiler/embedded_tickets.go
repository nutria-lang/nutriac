package compiler

import (
	"context"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/ast"
	"github.com/nutria-lang/nutriac/token"
)

// EmbeddedTickets is an experimental, single-purpose adapter, not a Go import
// mechanism. Allowing the import does not authorize a lookup. Zero denies all
// tickets. Trusted host code binds the repository/credentials and must respect
// cancellation and enforce its own provider-side time and byte limits.
type EmbeddedTickets struct {
	AllowedNumber int64
	Lookup        func(context.Context, int64) (title string, status EmbeddedTicketStatus)
}

type EmbeddedTicketStatus uint8

const (
	EmbeddedTicketFound EmbeddedTicketStatus = iota + 1
	EmbeddedTicketNotFound
	EmbeddedTicketUnavailable
)

func (m *machine) embeddedTicketModule() *module {
	run := m.embedded
	if run.ticketModule != nil {
		return run.ticketModule
	}
	pkg := &module{name: "tickets"}
	kind := &recordType{
		pkg:  pkg,
		name: token.Token{Text: "Ticket"},
		fields: []ast.Field{
			{Name: token.Token{Text: "number"}, Contract: token.Token{Text: "Int"}},
			{Name: token.Token{Text: "title"}, Contract: token.Token{Text: "String"}},
		},
		slots: map[string]int{"number": 0, "title": 1},
	}
	pkg.records = map[string]*recordType{"Ticket": kind}
	pkg.native = map[string]builtin{
		"Lookup": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 1 {
				panic(wrongArgumentCount(at, "tickets.Lookup", 1, len(args)))
			}
			number, ok := args[0].(int64)
			if !ok {
				m.fail(at, "tickets.Lookup requires an Int ticket number")
			}
			current := m.embedded
			if current == nil || current.tickets.Lookup == nil || number <= 0 || number != current.tickets.AllowedNumber {
				failEmbedded(at, token.EmbeddedDenied, "tickets.Lookup: the Go host did not grant this ticket")
			}
			if current.ticketAttempted {
				m.fail(at, "tickets.Lookup: one lookup attempt per run")
			}
			m.charge(at, 1)
			current.ticketAttempted = true
			title, status := current.tickets.Lookup(current.ctx, number)
			if err := current.ctx.Err(); err != nil {
				panic(embeddedCancellation{err: err})
			}
			switch status {
			case EmbeddedTicketFound:
				if len(title) <= 4096 && utf8.ValidString(title) {
					value := newRecordValue(kind, 2)
					value.values[0], value.values[1] = number, title
					return inputResult{value: value}
				}
			case EmbeddedTicketNotFound:
				return inputResult{failure: &inputFailure{code: "not_found", message: "ticket not found"}}
			}
			return inputResult{failure: &inputFailure{code: "unavailable", message: "the ticket service did not return a usable ticket"}}
		},
	}
	run.ticketModule = pkg
	return pkg
}
