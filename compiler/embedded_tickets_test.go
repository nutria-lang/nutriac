package compiler

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

const hostTicketSource = `pkg main
import host/tickets
fun Main() {
    match tickets.Lookup(42) {
        ok(ticket) { Println(ticket.title) }
        err(code, _) { Println(code) }
    }
}
`

func TestEmbeddedTicketBoundary(t *testing.T) {
	const twice = `pkg main
import host/tickets
fun Main() {
    let _ = tickets.Lookup(42)
    let _ = tickets.Lookup(42)
}
`
	for _, tc := range []struct {
		name, source          string
		grant                 int64
		registered            bool
		calls                 int
		title                 string
		status                EmbeddedTicketStatus
		output, message, code string
	}{
		{"import requires registration", hostTicketSource, 0, false, 0, "", 0, "", "not available", ""},
		{"registered does not grant", hostTicketSource, 0, true, 0, "", 0, "", "did not grant", token.EmbeddedDenied},
		{"denial cannot be caught by match", hostTicketSource, 43, true, 0, "", 0, "", "did not grant", token.EmbeddedDenied},
		{"one attempt even on miss", twice, 42, true, 1, "", EmbeddedTicketNotFound, "", "one lookup attempt", ""},
		{"missing is recoverable", hostTicketSource, 42, true, 1, "", EmbeddedTicketNotFound, "not_found\n", "", ""},
		{"unknown status is opaque", hostTicketSource, 42, true, 1, "private provider value", 99, "unavailable\n", "", ""},
		{"oversized title is rejected", hostTicketSource, 42, true, 1, strings.Repeat("x", 4097), EmbeddedTicketFound, "unavailable\n", "", ""},
		{"invalid UTF-8 is rejected", hostTicketSource, 42, true, 1, "\xff", EmbeddedTicketFound, "unavailable\n", "", ""},
		{"found", hostTicketSource, 42, true, 1, "a ticket", EmbeddedTicketFound, "a ticket\n", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			calls := 0
			opts := EmbeddedOptions{Source: tc.source, Stdout: &out}
			if tc.registered {
				opts.Tickets = &EmbeddedTickets{AllowedNumber: tc.grant, Lookup: func(_ context.Context, n int64) (string, EmbeddedTicketStatus) {
					calls++
					if n != 42 {
						t.Fatalf("wrong argument: %d", n)
					}
					return tc.title, tc.status
				}}
			}
			err := RunEmbedded(context.Background(), opts)
			if tc.message == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.code != "" {
				var d *token.Diagnostic
				if !errors.As(err, &d) || d.Code != tc.code {
					t.Fatalf("wrong diagnostic: %v", err)
				}
			}
			if calls != tc.calls || out.String() != tc.output {
				t.Fatalf("%d calls, output %q", calls, out.String())
			}
		})
	}
}

func TestEmbeddedTicketCancellationDoesNotReturnData(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var out bytes.Buffer
	issued := false
	err := RunEmbedded(ctx, EmbeddedOptions{Source: hostTicketSource, Stdout: &out, Tickets: &EmbeddedTickets{
		AllowedNumber: 42,
		Lookup: func(received context.Context, _ int64) (string, EmbeddedTicketStatus) {
			issued = true
			cancel()
			if !errors.Is(received.Err(), context.Canceled) {
				t.Fatal("callback context was not canceled")
			}
			return "must not escape", EmbeddedTicketFound
		},
	}})
	if !issued || !errors.Is(err, context.Canceled) || out.Len() != 0 {
		t.Fatalf("issued=%t, error=%v, out=%q", issued, err, out.String())
	}
}
