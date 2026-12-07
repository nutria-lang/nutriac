package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

var roundingCases = []struct {
	method             string
	negative, positive int64
}{
	{"FloorToInt", -4, 3},
	{"CeilToInt", -3, 4},
	{"TruncToInt", -3, 3},
}

func TestRoundingToInt(t *testing.T) {
	for _, tc := range roundingCases {
		t.Run(tc.method, func(t *testing.T) {
			variables := []struct {
				expr string
				want int64
			}{
				{"-3.7", tc.negative},
				{"3.7", tc.positive},
				{"3.0", 3},
				{"-0.0", 0},
				{"9007199254740993", 9007199254740993},
				{"9223372036854775807", 9223372036854775807},
				{"-9223372036854775807 - 1", -9223372036854775807 - 1},
				{"-9223372036854775808.0", -9223372036854775807 - 1},
				{"9223372036854774784.0", 9223372036854774784},
			}
			var code, want strings.Builder
			code.WriteString("pkg main\nimport (math, core/result)\nfun Main() {\n")
			for _, v := range variables {
				fmt.Fprintf(&code, "    Println(math.%s(%s), result.Value(math.Try%s(%s)))\n", tc.method, v.expr, tc.method, v.expr)
				fmt.Fprintf(&want, "%d %d\n", v.want, v.want)
			}
			code.WriteString("}\n")
			entry := source(t, t.TempDir(), "main.nutria", code.String())
			var out bytes.Buffer
			if err := Run(entry, &out); err != nil || out.String() != want.String() {
				t.Fatalf("err=%v, output=%q, want %q", err, out.String(), want.String())
			}
		})
	}
}

func TestRoundingRangeResultKeepsBatchRunning(t *testing.T) {
	for _, tc := range roundingCases {
		t.Run(tc.method, func(t *testing.T) {
			body := fmt.Sprintf("pkg main\nimport math\nfun Main() {\n    for value := [2, 9223372036854775808.0, -9223372036854777856.0, -3.7] {\n        match math.Try%s(value) {\n            ok(n) { Println(n) }\n            err(code, _) { Println(code) }\n        }\n    }\n}\n", tc.method)
			entry := source(t, t.TempDir(), "main.nutria", body)
			var out bytes.Buffer
			want := fmt.Sprintf("2\nout_of_range\nout_of_range\n%d\n", tc.negative)
			if err := Run(entry, &out); err != nil || out.String() != want {
				t.Fatalf("err=%v, output=%q, want %q", err, out.String(), want)
			}
		})
	}
}

func TestRoundingFatalDiagnostics(t *testing.T) {
	for _, tc := range roundingCases {
		for _, test := range []struct{ name, args, want string }{
			{tc.method, "9223372036854775808.0", "outside the Int range"},
			{tc.method, "-9223372036854777856.0", "outside the Int range"},
			{tc.method, "true", "got boolean"},
			{"Try" + tc.method, "\"3.7\"", "got string"},
			{"Try" + tc.method, "", "expects one"},
			{"Try" + tc.method, "1, 2", "expects one"},
		} {
			t.Run(test.name+"("+test.args+")", func(t *testing.T) {
				prefix := "    math." + test.name
				line := prefix + "(" + test.args + ")"
				entry := source(t, t.TempDir(), "main.nutria", "pkg main\nimport math\nfun Main() {\n"+line+"\n    Println(\"not reached\")\n}\n")
				var out bytes.Buffer
				var d *token.Diagnostic
				err := RunWithOptions(entry, &out, RunOptions{IncludeSource: true})
				if !errors.As(err, &d) || d.Code != token.NumericConversion || d.At.Line != 4 ||
					d.At.Column != len(prefix)+1 || d.SourceLine != line || !strings.Contains(d.Message, test.want) || out.Len() != 0 {
					t.Fatalf("err=%v, output=%q, want %q at 4:%d", err, out.String(), test.want, len(prefix)+1)
				}
			})
		}
	}
}
