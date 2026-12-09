package compiler

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestTypeMatchGuards(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
    let counts = {"subject": 0, "guard": 0}
    for subject := ["other", -1, 0, 1, 2] {
        match Subject(counts, subject) {
            case Int(n) if Count(counts, n < 0) { Println("negative"); continue }
            case Int(n) if Count(counts, n < 2) {
                n += 10
                Println(n)
                continue
            }
            case 2 { Println("literal after guards"); break }
            case Int(n) { Println("remaining", n) }
            else { Println("fallback") }
        }
    }
    Println(counts["subject"], counts["guard"], Classify(true))
}
fun Subject(counts, value) {
    counts["subject"] += 1
    ret value
}
fun Count(counts, answer) {
    counts["guard"] += 1
    ret answer
}
fun Classify(value) {
    match value {
        case Bool if false { ret "no" }
        case Bool(x) if x { ret "yes" }
        case Bool { ret "false" }
        else { ret "other" }
    }
}
`)
	var out bytes.Buffer
	want := "fallback\nnegative\n10\n11\nliteral after guards\n5 7 yes\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestTypeMatchGuardDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, arms, code, message string }{
		{"covered guard", "case Int {}\ncase Int(n) if n < 0 {}\nelse {}", token.InvalidMatch, "already covered"},
		{"covered by bool literals", "case true {}\ncase false {}\ncase Bool(x) if x {}\nelse {}", token.InvalidMatch, "true and false are already covered"},
		{"guard requires type", "case 1 if true {}\nelse {}", token.Unexpected, "requires a type case"},
		{"guard requires expression", "case Int(n) if ) {}\nelse {}", token.Unexpected, "expected"},
		{"fallback still required", "case Int(n) if n < 0 {}", token.Unexpected, "requires a final else"},
		{"Result guard not allowed", "ok(value) if true {}\nerr(_, _) {}", token.Unexpected, "expected {"},
		{"else guard not allowed", "case Int {}\nelse if true {}", token.Unexpected, "expected {"},
		{"undefined in guard", "case Int(n) if missing {}\nelse {}", token.UndefinedName, "undefined name missing"},
		{"case local not visible", "case Int(n) if local {}\nelse {}", token.UndefinedName, "undefined name local"},
		{"binding does not leak", "case Int(n) if false {}\ncase String if n == 0 {}\nelse {}", token.UndefinedName, "undefined name n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main() {\nmatch 1 {\n"+tc.arms+"\n}\n}\n")
			var out bytes.Buffer
			err := Run(entry, &out)
			var d *token.Diagnostic
			if !errors.As(err, &d) || d.Code != tc.code || !strings.Contains(d.Message, tc.message) || out.Len() != 0 {
				t.Fatalf("got %q, %v; want %s %q and no output", out.String(), err, tc.code, tc.message)
			}
			diags := Check(entry, nil).Diagnostics
			if len(diags) != 1 || diags[0].Message != d.Message || diags[0].Code != d.Code {
				t.Fatalf("check: %#v, want same diagnostic as run", diags)
			}
		})
	}
}

func TestTypeMatchGuardRequiresBoolAtRuntime(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main() {\nmatch 1 {\ncase Int(n) if n {}\nelse { Println(\"unexpected\") }\n}\n}\n")
	var out bytes.Buffer
	var d *token.Diagnostic
	if err := Run(entry, &out); !errors.As(err, &d) || d.At.Line != 4 || d.At.Column != 16 ||
		!strings.Contains(d.Message, "expected boolean, got integer") || out.Len() != 0 {
		t.Fatalf("got %q, %v; want Bool error at guard", out.String(), err)
	}
}

func TestTypeMatchGuardDefinition(t *testing.T) {
	const src = "pkg main\nfun Main() {\n    match 0 {\n        case Int(n) if n < 2 {}\n        else {}\n    }\n}\n"
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	entry := source(t, root, "main.nutria", "pkg main\nfun Main() {}")
	got := FindDefinition(entry, map[string]string{entry: src}, entry, token.Point{Line: 4, Column: 24})
	if got == nil || got.File != entry || got.Range != (token.Span{4, 18, 4, 19}) {
		t.Fatalf("definition = %+v, want binding of n in unsaved guard", got)
	}
}
