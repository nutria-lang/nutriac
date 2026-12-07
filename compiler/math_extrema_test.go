package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestMathAbsAndExtremaValues(t *testing.T) {
	for _, tc := range []struct{ expr, want string }{
		{"math.Abs(-42)", "42"},
		{"math.Abs(42)", "42"},
		{"math.Abs(-3.0)", "3.0"},
		{"math.Abs(-0.0)", "0.0"},
		{"math.Abs(-9007199254740993)", "9007199254740993"},
		{"math.Abs(-9223372036854775807)", "9223372036854775807"},
		{"math.Min(9223372036854775807, 9223372036854775806)", "9223372036854775806"},
		{"math.Max(9007199254740992, 9007199254740993)", "9007199254740993"},
		{"math.Min(3.7, -2.0)", "-2.0"},
		{"math.Max(3.0, -2.0)", "3.0"},
		{"math.Min(-4, -4)", "-4"},
		{"math.Max(0, -2)", "0"},
		{"math.Min(0.0, -0.0)", "-0.0"},
		{"math.Min(-0.0, 0.0)", "-0.0"},
		{"math.Max(0.0, -0.0)", "0.0"},
		{"math.Max(-0.0, 0.0)", "0.0"},
		{"math.Min(0.0, 0.0)", "0.0"},
		{"math.Max(-0.0, -0.0)", "-0.0"},
		{"result.Value(math.TryAbs(-3.0))", "3.0"},
		{"result.Value(math.TryAbs(-9007199254740993))", "9007199254740993"},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			body := fmt.Sprintf("pkg main\nimport (math, core/result, enc/json)\nfun Main() { Println(json.Dumps(%s)) }\n", tc.expr)
			entry := source(t, t.TempDir(), "main.nutria", body)
			var out bytes.Buffer
			if err := Run(entry, &out); err != nil || out.String() != tc.want+"\n" {
				t.Fatalf("err=%v output=%q, want %q", err, out.String(), tc.want)
			}
		})
	}
}

func TestMathTryAbsContinuesAfterOverflow(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", "pkg main\nimport math\nfun Main() {\n    for v := [-3, -9223372036854775807 - 1, 4] {\n        match math.TryAbs(v) {\n            ok(n) { Println(n) }\n            err(code, _) { Println(code) }\n        }\n    }\n}\n")
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "3\nout_of_range\n4\n" {
		t.Fatalf("err=%v output=%q", err, out.String())
	}
}

func TestMathAbsAndExtremaDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, args, want string }{
		{"Abs", "-9223372036854775807 - 1", "outside the Int range"},
		{"Abs", "true", "got boolean"},
		{"Abs", "1, 2", "expects one"},
		{"TryAbs", "\"3.0\"", "got string"},
		{"TryAbs", "", "expects one"},
		{"Min", "3, 3.5", "got integer and float"},
		{"Max", "3.5, 3", "got float and integer"},
		{"Min", "true, true", "got boolean and boolean"},
		{"Max", "\"a\", \"b\"", "got string and string"},
		{"Min", "1", "expects exactly two"},
		{"Max", "1, 2, 3", "expects exactly two"},
	} {
		t.Run(tc.name+"("+tc.args+")", func(t *testing.T) {
			prefix := "    math." + tc.name
			line := prefix + "(" + tc.args + ")"
			body := "pkg main\nimport math\nfun Main() {\n" + line + "\n    Println(\"not reached\")\n}\n"
			entry := source(t, t.TempDir(), "main.nutria", body)
			var out bytes.Buffer
			var d *token.Diagnostic
			err := RunWithOptions(entry, &out, RunOptions{IncludeSource: true})
			if !errors.As(err, &d) || d.Code != token.NumericConversion || d.At.Line != 4 ||
				d.At.Column != len(prefix)+1 || d.SourceLine != line || !strings.Contains(d.Message, tc.want) || out.Len() != 0 {
				t.Fatalf("err=%v output=%q, want %q at 4:%d", err, out.String(), tc.want, len(prefix)+1)
			}
		})
	}
}
