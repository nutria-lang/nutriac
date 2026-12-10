package compiler

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestImportShadowBindings(t *testing.T) {
	for _, tc := range []struct {
		name, body, suffix, suggestion string
		at                             token.Span
	}{
		{"let", "let x = 6; x.Compile(\"[\")", "", "x_", token.Span{5, 5, 5, 6}},
		{"nested let, occupied suffix", "let x_ = 1; if false { let x = 6 }", "", "x__", token.Span{}},
		{"loop key", "for x, x_ := [1] {}", "", "x__", token.Span{}},
		{"loop value", "for _, x := [1] {}", "", "x_", token.Span{}},
		{"typed match", "match 1 { case Int(x) {} else {} }", "", "x_", token.Span{}},
		{"result match", "match x.TryCompile(\"x\") { ok(x) {} err(_, _) {} }", "", "x_", token.Span{}},
		{"result error binding", "match x.TryCompile(\"x\") { ok(_) {} err(x, x_) {} }", "", "x__", token.Span{}},
		{"function parameter", "", "fun Helper(x, x_) {}", "x__", token.Span{}},
		{"closure parameter", "let callback = fun(x) { ret x }", "", "x_", token.Span{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := source(t, t.TempDir(), "main.nutria", "pkg main\nimport regex as x\nfun Main() {\nlet q = 0; Println(\"not reached\")\n"+tc.body+"\n}\n"+tc.suffix)
			var out bytes.Buffer
			var d *token.Diagnostic
			err := Run(file, &out)
			if !errors.As(err, &d) || d.Code != token.ImportShadow || out.Len() != 0 {
				t.Fatalf("expected static error before any output, got %v (%q)", err, out.String())
			}
			if tc.at.Valid() && d.Range != tc.at {
				t.Fatalf("wrong span: %v, want %v", d.Range, tc.at)
			}
			check := Check(file, nil).Diagnostics
			if len(check) != 1 || check[0].Code != token.ImportShadow ||
				!strings.Contains(check[0].Message, "imported at 2:17") ||
				check[0].Hint != "Rename the binding to \""+tc.suggestion+"\"." {
				t.Fatalf("unexpected check diagnostics: %#v / %v", check, check)
			}
		})
	}
}

func TestImportAliasShadowingIsPerFile(t *testing.T) {
	root := t.TempDir()
	source(t, root, "other.nutria", "pkg main\nfun Other(regex) { ret regex }\n")
	entry := source(t, root, "main.nutria", "pkg main\nimport regex as x\nfun Main() { let regex = 6; let x_ = Other(regex); Println(x_, x.Match(x.Compile(\"q\"), \"q\")) }\n")
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "6 true\n" {
		t.Fatalf("got %v, %q", err, out.String())
	}
	if ds := Check(entry, nil).Diagnostics; len(ds) != 0 {
		t.Fatal(ds)
	}
	root = t.TempDir()
	source(t, root, "helper/helper.nutria", "pkg helper\nfun Value() { ret 1 }\n")
	entry = source(t, root, "main.nutria", "pkg main\nimport helper\nfun Main() { let helper=2 }\n")
	if ds := Check(entry, nil).Diagnostics; len(ds) != 1 || ds[0].Code != token.ImportShadow ||
		ds[0].Hint != "Rename the binding to \"helper_\"." {
		t.Fatal(ds)
	}
}

func TestImportShadowInPropertyAndREPL(t *testing.T) {
	file := source(t, t.TempDir(), "main.nutria", "pkg main\nimport regex as x\ntest \"property\"(x: Int) { Println(x) }\n")
	var d *token.Diagnostic
	if err := RunTest(file, "property", io.Discard); !errors.As(err, &d) || d.Code != token.ImportShadow {
		t.Fatalf("generated input should not shadow import: %v", err)
	}
	var out bytes.Buffer
	repl, err := NewREPL(t.TempDir(), &out)
	if err != nil {
		t.Fatal(err)
	}
	if err = repl.Eval("import regex as x"); err != nil {
		t.Fatal(err)
	}
	if err = repl.Eval("let x = 6"); !errors.As(err, &d) || d.Code != token.ImportShadow ||
		!strings.Contains(d.Message, "earlier in this session") || d.Hint != "Rename the binding to \"x_\"." {
		t.Fatalf("unexpected REPL diagnostic: %v", err)
	}
	for _, src := range []string{"let x_ = 6", "x.Match(x.Compile(\"a\"), \"a\")", "x_"} {
		if err = repl.Eval(src); err != nil {
			t.Fatal(err)
		}
	}
	if out.String() != "true\n6\n" {
		t.Fatalf("unexpected REPL state: %q", out.String())
	}
}
