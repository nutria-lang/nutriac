package compiler

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestValueMatchOrderAndControl(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
    let case = {"calls": 0}
    for item := [0, 0.0, false, 7, [1, "mixed"], {"a": 1}, {"set"}, "x", null, "unused"] {
        match Read(case, item) {
            case 0 { Println("int zero"); continue }
            case -0.0 { Println("float zero"); continue }
            case false { Println("false"); continue }
            case Int(n) { n += 1; Println(n); continue }
            case List(xs) { Println(Len(xs)); continue }
            case Set { Println("set"); continue }
            case Dict { Println("dict"); continue }
            case "x" { Println("x"); continue }
            case null { break }
            else { Println("unexpected") }
        }
        Println("never")
    }
    Println(case["calls"], Describe(true), Describe(-9223372036854775808))
}
fun Read(counter, value) {
    counter["calls"] += 1
    ret value
}
fun Describe(value) {
    match value {
        case -9223372036854775808 { ret "min" }
        else { ret "other" }
    }
}
`)
	var out bytes.Buffer
	want := "int zero\nfloat zero\nfalse\n8\n2\ndict\nset\nx\n9 other min\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestValueMatchDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, arms, code, message string }{
		{"covered literal", "case Int {}\ncase +0 {}\nelse {}", token.InvalidMatch, "already covered by case at 5:6"},
		{"signed float zero", "case -0.0 {}\ncase 0e0 {}\nelse {}", token.InvalidMatch, "already covered"},
		{"both bool values", "case true {}\ncase false {}\ncase Bool {}\nelse {}", token.InvalidMatch, "true and false are already covered"},
		{"duplicate type", "case List {}\ncase List(items) {}\nelse {}", token.InvalidMatch, "already covered"},
		{"duplicate null", "case null {}\ncase null {}\nelse {}", token.InvalidMatch, "already covered"},
		{"unknown type", "case Number {}\nelse {}", token.InvalidMatch, "unknown match type"},
		{"no fallback", "case Int {}", token.Unexpected, "requires a final else"},
		{"fallback before case", "else {}\ncase Int {}", token.Unexpected, "must be the last arm"},
		{"fallback twice", "case Int {}\nelse {}\nelse {}", token.Unexpected, "must be the last arm"},
		{"mixed Result first", "ok(_) {}\ncase Int {}\nelse {}", token.Unexpected, "cannot mix Result"},
		{"mixed ordinary first", "case Int {}\nerr(_, _) {}\nelse {}", token.Unexpected, "do not mix"},
		{"expression pattern", "case 1 + 1 {}\nelse {}", token.Unexpected, "expected {"},
		{"range", "case 9223372036854775808 {}\nelse {}", token.Unexpected, "out of range"},
		{"scope", "case Int(n) {}\nelse { Println(n) }", token.UndefinedName, "undefined name n"},
		{"shadow", "case Int(value) {}\nelse {}", "", "would shadow a visible local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main() {\nlet value = 7; Println(\"not reached\")\nmatch value {\n"+tc.arms+"\n}\n}\n")
			var out bytes.Buffer
			err := Run(entry, &out)
			var d *token.Diagnostic
			if !errors.As(err, &d) || d.Code != tc.code || !strings.Contains(d.Message, tc.message) || out.Len() != 0 {
				t.Fatalf("run: got %q, %#v; want %s %q and no output", out.String(), err, tc.code, tc.message)
			}
			diags := Check(entry, nil).Diagnostics
			if len(diags) != 1 || diags[0].Message != d.Message || diags[0].Code != d.Code {
				t.Fatalf("check: %#v, want same diagnostic as run", diags)
			}
			if tc.name == "covered literal" && (d.Range != (token.Span{6, 6, 6, 8}) || !strings.Contains(d.Hint, "Move")) {
				t.Fatalf("unreachable pattern should mark +0 and propose a fix: %+v", d)
			}
		})
	}
}

func TestValueMatchResultNeedsExplicitHandling(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
import enc/json
fun Main() {
    match json.TryLoad("missing.json") {
        case null {}
        else { Println("swallowed") }
    }
}`)
	var out bytes.Buffer
	if err := Run(entry, &out); err == nil || !strings.Contains(err.Error(), "use ok and err arms") || out.Len() != 0 {
		t.Fatalf("got %q, %v; want explicit Result handling", out.String(), err)
	}
}

func TestValueMatchArmDefinition(t *testing.T) {
	const src = "pkg main\nfun Main() {\n    match 0 {\n        case Int(n) {\n            Println(n)\n        }\n        else {}\n    }\n}\n"
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	entry := source(t, root, "main.nutria", "pkg main\nfun Main() {}")
	got := FindDefinition(entry, map[string]string{entry: src}, entry, token.Point{Line: 5, Column: 21})
	if got == nil || got.File != entry || got.Range != (token.Span{4, 18, 4, 19}) {
		t.Fatalf("definition = %+v, want binding of n in unsaved case arm", got)
	}
}
