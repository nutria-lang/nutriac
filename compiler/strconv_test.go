package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestStrconvParseInt(t *testing.T) {
	for _, tc := range []struct {
		input string
		value int64
		code  string
	}{
		{"0", 0, ""}, {"-0", 0, ""}, {"+42", 42, ""}, {"0042", 42, ""},
		{"-0042", -42, ""}, {"4815162342", 4815162342, ""},
		{"9007199254740993", 9007199254740993, ""},
		{"9223372036854775807", 9223372036854775807, ""},
		{"-9223372036854775808", -9223372036854775808, ""},
		{strings.Repeat("0", 128) + "42", 42, ""},
		{"9223372036854775808", 0, "out_of_range"},
		{"-9223372036854775809", 0, "out_of_range"},
		{"", 0, "invalid_integer"}, {"-", 0, "invalid_integer"},
		{"+", 0, "invalid_integer"}, {" 42", 0, "invalid_integer"},
		{"42 ", 0, "invalid_integer"}, {"42\n", 0, "invalid_integer"},
		{"4_2", 0, "invalid_integer"}, {"٤٢", 0, "invalid_integer"},
		{"0x2a", 0, "invalid_integer"}, {"1e3", 0, "invalid_integer"},
		{"3.7", 0, "invalid_integer"}, {"--42", 0, "invalid_integer"},
		{"18446744073709551616x", 0, "invalid_integer"},
	} {
		t.Run(fmt.Sprintf("%q", tc.input), func(t *testing.T) {
			n, code, _ := parseDecimalInt(tc.input)
			if n != tc.value || code != tc.code {
				t.Fatalf("got (%d, %q), want (%d, %q)", n, code, tc.value, tc.code)
			}
		})
	}
}

func TestStrconvREPL(t *testing.T) {
	var out bytes.Buffer
	r, err := NewREPL(t.TempDir(), &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"import strconv",
		"import core/result",
		"let n = -9223372036854775808",
		"let s = strconv.FormatInt(n)",
		"strconv.ParseInt(s) == n",
		"result.Code(strconv.TryParseInt(\"18446744073709551616x\"))",
	} {
		if err := r.Eval(line); err != nil {
			t.Fatal(err)
		}
	}
	if want := "true\n\"invalid_integer\"\n"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestStrconvDiagnostics(t *testing.T) {
	for _, tc := range []struct{ call, message string }{
		{`ParseInt(" 42 ")`, "ASCII decimal digits"},
		{`ParseInt("9223372036854775808")`, "outside the Int range"},
		{`ParseInt()`, "one String argument"},
		{`TryParseInt("42", "43")`, "one String argument"},
		{`TryParseInt(42)`, "expects String, got integer"},
		{`FormatInt(42.0)`, "expects Int, got float"},
		{`FormatInt()`, "one Int argument"},
	} {
		t.Run(tc.call, func(t *testing.T) {
			line := "    strconv." + tc.call
			entry := source(t, t.TempDir(), "main.nutria",
				"pkg main\nimport strconv\nfun Main() {\n"+line+"\n    Println(\"unreachable\")\n}\n")
			var out bytes.Buffer
			var d *token.Diagnostic
			err := RunWithOptions(entry, &out, RunOptions{IncludeSource: true})
			if !errors.As(err, &d) || d.Code != token.NumericConversion || d.At.Line != 4 ||
				d.At.Column != strings.IndexByte(line, '(')+1 || d.SourceLine != line ||
				!strings.Contains(d.Message, tc.message) || out.Len() != 0 {
				t.Fatalf("err=%v output=%q, want %q at call site", err, out.String(), tc.message)
			}
		})
	}
}
