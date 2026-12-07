package compiler

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestExactNumericConversions(t *testing.T) {
	const code = "pkg main\nimport (math, enc/json)\nfun Main() {\n"
	for _, tc := range []struct{ name, expr, want string }{
		{"average", "math.ToFloat(5) / math.ToFloat(2)", "2.5"},
		{"whole float", "math.ToInt(3.0)", "3"},
		{"negative whole float", "math.ToInt(-3.0)", "-3"},
		{"float result type", "json.Dumps(math.ToFloat(42))", "42.0"},
		{"first boundary", "math.ToInt(math.ToFloat(9007199254740992))", "9007199254740992"},
		{"larger exact integer", "math.ToInt(math.ToFloat(9007199254740994))", "9007199254740994"},
		{"negative larger exact integer", "math.ToInt(math.ToFloat(-9007199254740994))", "-9007199254740994"},
		{"signed minimum", "math.ToInt(math.ToFloat(-9223372036854775807 - 1))", "-9223372036854775808"},
		{"next below upper bound", "math.ToInt(9223372036854774784.0)", "9223372036854774784"},
		{"negative zero", "math.ToInt(json.Loads(\"-0.0\"))", "0"},
		{"already rounded JSON float", "math.ToInt(json.Loads(\"9007199254740993.0\"))", "9007199254740992"},
		{"integer division unchanged", "5 / 2", "2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", code+"    Println("+tc.expr+")\n}\n")
			var out bytes.Buffer
			if err := Run(entry, &out); err != nil || out.String() != tc.want+"\n" {
				t.Fatalf("err=%v, output=%q, want %q", err, out.String(), tc.want+"\n")
			}
		})
	}
}

func TestNumericConversionDiagnostics(t *testing.T) {
	for _, tc := range []struct {
		call, want string
		column     int
	}{
		{"math.ToInt(3.7)", "math.ToInt: 3.7 is not a whole number", 15},
		{"math.ToInt(-3.7)", "not a whole number", 15},
		{"math.ToInt(9223372036854775808.0)", "outside the Int range", 15},
		{"math.ToInt(-9223372036854777856.0)", "outside the Int range", 15},
		{"math.ToFloat(9223372036854775807)", "cannot be represented exactly as Float", 17},
		{"math.ToFloat(9007199254740993)", "cannot be represented exactly as Float", 17},
		{"math.ToFloat(-9007199254740993)", "cannot be represented exactly as Float", 17},
		{"math.ToFloat(5.0)", "expects Int, got float", 17},
		{"math.ToFloat(true)", "expects Int, got boolean", 17},
		{"math.ToInt(3)", "expects Float, got integer", 15},
		{"math.ToInt(\"3.0\")", "expects Float, got string", 15},
		{"math.ToInt()", "expects one Float argument", 15},
		{"math.ToFloat(1, 2)", "expects one Int argument", 17},
	} {
		t.Run(tc.call, func(t *testing.T) {
			body := "pkg main\nimport math\nfun Main() {\n    " + tc.call + "\n    Println(\"not reached\")\n}\n"
			entry := source(t, t.TempDir(), "main.nutria", body)
			var out bytes.Buffer
			err := RunWithOptions(entry, &out, RunOptions{IncludeSource: true})
			resolved, pathErr := filepath.EvalSymlinks(entry)
			if pathErr != nil {
				t.Fatal(pathErr)
			}
			var d *token.Diagnostic
			if !errors.As(err, &d) || !strings.Contains(d.Message, tc.want) || d.At.File != resolved ||
				d.Code != token.NumericConversion || d.At.Line != 4 || d.At.Column != tc.column || d.SourceLine != "    "+tc.call || out.Len() != 0 {
				t.Fatalf("err=%+v diagnostic=%+v output=%q, want %q at 4:%d", err, d, out.String(), tc.want, tc.column)
			}
		})
	}
}

func TestExactConversionsInREPL(t *testing.T) {
	var out bytes.Buffer
	repl, err := NewREPL(t.TempDir(), &out)
	if err != nil {
		t.Fatal(err)
	}
	if err := repl.Eval("import math"); err != nil {
		t.Fatal(err)
	}
	if err := repl.Eval("math.ToInt(3.7)"); err == nil {
		t.Fatal("expected fractional conversion to fail")
	}
	if err := repl.Eval("math.ToFloat(5) / math.ToFloat(2)"); err != nil || out.String() != "2.5\n" {
		t.Fatalf("err=%v, output=%q", err, out.String())
	}
}
