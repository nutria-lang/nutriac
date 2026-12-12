package compiler

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

const setImports = "pkg main\nimport collections/set\n"

func TestSetAPI(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", setImports+`fun Main() {
    let seen = set.New()
    let independent = set.New()
    let alias = seen
    Println(Len(seen), set.Contains(seen, "1"))
    Println(Insert(alias, "1"), set.Add(seen, 1), set.Add(seen, true))
    Println(set.Add(alias, "1"), Len(seen), Len(independent))
    Println(set.Contains(seen, "1"), set.Contains(seen, 1), set.Contains(seen, true), set.Contains(seen, false))
    for member := seen {
        Println(set.Contains(alias, member))
        break
    }
    Println(set.Add(seen, "after"))
    for member := seen { Println(member) }
    let literal = {"first", "second", "first"}
    Println(set.Add(literal, "second"), set.Add(literal, "third"))
    for member := literal { Println(member) }
}
fun Insert(target: Set, member) { ret set.Add(target, member) }
`)
	var out bytes.Buffer
	const want = "0 false\ntrue true true\nfalse 3 0\ntrue true true false\ntrue\ntrue\n1\n1\ntrue\nafter\nfalse true\nfirst\nsecond\nthird\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestSetDiagnostics(t *testing.T) {
	for _, tc := range []struct{ setup, call, closer, want string }{
		{"", "set.New(1)", "", "expects no arguments"},
		{"", "set.Add(set.New())", "", "expects a set and one member"},
		{"", "set.Contains()", "", "expects a set and one member"},
		{"", `set.Add({}, "a")`, "", "expects a set, got dictionary"},
		{"", `set.Contains([], "a")`, "", "expects a set, got list"},
		{"", `set.Add(set.New(), 1.0)`, "", "set elements must be strings, integers, or booleans"},
		{"", `set.Contains(set.New(), null)`, "", "set elements must be strings, integers, or booleans"},
		{`let seen = {"a"}; let alias = seen; for item := seen {`, `set.Add(alias, "a")`, "}", "cannot add to a set during iteration"},
		{`let seen = {"a"}; for item := seen {`, `set.Add(seen, "b")`, "}", "cannot add to a set during iteration"},
	} {
		t.Run(tc.call, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", setImports+"fun Main() {\n"+tc.setup+"\n    "+tc.call+"\n"+tc.closer+"\n    Println(\"continued\")\n}\n")
			var out bytes.Buffer
			var diag *token.Diagnostic
			if err := RunWithSource(entry, &out); !errors.As(err, &diag) || diag.At.Line != 5 ||
				!strings.Contains(diag.SourceLine, tc.call) || !strings.Contains(diag.Message, tc.want) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want %q on the call line", out.String(), err, tc.want)
			}
		})
	}
}

func TestSetAddBudgetDoesNotMutate(t *testing.T) {
	s := newOrdered(true)
	m := &machine{steps: DefaultRunSteps}
	defer func() {
		diag, ok := recover().(*token.Diagnostic)
		if !ok || !strings.Contains(diag.Message, "execution step limit exceeded") || len(s.keys) != 0 || len(s.items) != 0 {
			t.Fatal("set.Add should stop on budget exhaustion without changing the set")
		}
	}()
	setModule().native["Add"](m, token.Pos{}, []any{s, "a"})
}

func TestSetREPL(t *testing.T) {
	var out bytes.Buffer
	r, err := NewREPL(t.TempDir(), &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"import collections/set", "let seen = set.New()", `set.Add(seen, "a")`, `set.Contains(seen, "a")`} {
		if err := r.Eval(line); err != nil {
			t.Fatal(err)
		}
	}
	if got := out.String(); got != "true\ntrue\n" {
		t.Fatalf("unexpected REPL output: %q", got)
	}
}

func TestSetStreamingRetainsOnlyMemberValues(t *testing.T) {
	dir := t.TempDir()
	source(t, dir, "paths.txt", "alpha\nbeta\nalpha\n\ngamma\n")
	entry := source(t, dir, "main.nutria", `pkg main
import (collections/set, io/text)
fun Main() {
    let seen = set.New()
    for line := text.Lines("paths.txt") {
        Println(set.Contains(seen, line), set.Add(seen, line), set.Contains(seen, line))
    }
    for member := seen { Println("[", member, "]") }
}
`)
	const want = "false true true\nfalse true true\ntrue false true\nfalse true true\nfalse true true\n[ alpha ]\n[ beta ]\n[  ]\n[ gamma ]\n"
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}
