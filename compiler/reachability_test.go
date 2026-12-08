package compiler

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

const unreachableInClosure = `pkg main

import core/test

fun Main() {
    let add = fun(a, b) {
        let temp = 0
        ret a + b
        Print(temp)
    }

    Print(add(4, 5))
}
`

func TestUnreachableCodeAfterReturnInClosure(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", unreachableInClosure)
	assertDiagnostic := func(d *token.Diagnostic) {
		t.Helper()
		if d.Code != token.UnreachableCode || d.Range != (token.Span{9, 9, 9, 10}) ||
			d.Message != "unreachable statement after ret" || !strings.Contains(d.Hint, "line 8") ||
			strings.TrimSpace(d.SourceLine) != "Print(temp)" {
			t.Fatalf("wrong diagnostic: %+v", d)
		}
	}
	diagnostics := Check(entry, nil).Diagnostics
	if len(diagnostics) != 1 {
		t.Fatalf("diagnostics: %v", diagnostics)
	}
	assertDiagnostic(diagnostics[0])

	var output bytes.Buffer
	var d *token.Diagnostic
	if err := RunWithSource(entry, &output); !errors.As(err, &d) || output.Len() != 0 {
		t.Fatalf("err=%v output=%q", err, output.String())
	}
	assertDiagnostic(d)
}

func TestStructuralReachability(t *testing.T) {
	for _, c := range []struct {
		name, body, cause string
	}{
		{"return", `ret; Println(1); Println(2)`, "ret"},
		{"complete if", `if true { ret } else { ret }; Println(1)`, "if branches"},
		{"complete elseif", `if true { ret } elseif false { ret } else { ret }; Println(1)`, "if branches"},
		{"complete ordinary match", `match 1 { case 1 { ret } else { ret } }; Println(1)`, "match arms"},
		{"complete result match", `match json.TryLoad("value.json") { ok(_) { ret } err(_,_) { ret } }; Println(1)`, "match arms"},
		{"break", `for x := [1] { break; Println(x) }; Println(2)`, "break"},
		{"continue", `for x := [1] { continue; Println(x) }; Println(2)`, "continue"},
		{"mixed exits", `for x := [1] { if x == 1 { break } else { ret }; Println(x) }; Println(2)`, "if branches"},
		{"partial if", `if false { ret }; Println(6)`, ""},
		{"partial elseif", `if false { ret } elseif false { ret }; Println(6)`, ""},
		{"partial match", `match 1 { case 2 { ret } else {} }; Println(6)`, ""},
		{"loop may not run", `for x := [] { ret }; Println(6)`, ""},
		{"loop break is local", `for x := [1] { break }; Println(6)`, ""},
		{"closure return is local", `let fn = fun() { ret 6 }; Println(fn())`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nimport enc/json\nfun Main() { "+c.body+" }\n")
			diagnostics := Check(entry, nil).Diagnostics
			if c.cause == "" {
				var output bytes.Buffer
				if len(diagnostics) != 0 {
					t.Fatal(diagnostics)
				}
				if err := Run(entry, &output); err != nil || output.String() != "6\n" {
					t.Fatalf("err=%v output=%q", err, output.String())
				}
			} else if len(diagnostics) != 1 || diagnostics[0].Code != token.UnreachableCode ||
				diagnostics[0].At.Line != 3 || !strings.Contains(diagnostics[0].Message, c.cause) {
				t.Fatal(diagnostics)
			}
		})
	}
}
