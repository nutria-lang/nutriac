package compiler

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestParseDecimalFloatBoundaries(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
		code string
	}{
		{"9.8", 9.8, ""},
		{"9", 9, ""},
		{"+0009.80", 9.8, ""},
		{"1e-3", 0.001, ""},
		{"+9.8E+1", 98, ""},
		{"9007199254740993", 9007199254740992, ""},
		{"1.7976931348623157e308", math.MaxFloat64, ""},
		{"5e-324", math.SmallestNonzeroFloat64, ""},
		{"1e-400", 0, ""},
		{"-1e-400", math.Copysign(0, -1), ""},
		{"-0", math.Copysign(0, -1), ""},
		{"-0.0E+1000", math.Copysign(0, -1), ""},
		{"1e9999", 0, "out_of_range"},
		{"-1e9999", 0, "out_of_range"},
		{"1e9999junk", 0, "invalid_float"},
		{".5", 0, "invalid_float"},
		{"5.", 0, "invalid_float"},
		{"", 0, "invalid_float"},
		{"+", 0, "invalid_float"},
		{"5e", 0, "invalid_float"},
		{"5e-", 0, "invalid_float"},
		{"5.0e+ x", 0, "invalid_float"},
		{" 9.8", 0, "invalid_float"},
		{"9.8\n", 0, "invalid_float"},
		{"١.٢", 0, "invalid_float"},
		{"1_000", 0, "invalid_float"},
		{"0x1p2", 0, "invalid_float"},
		{"NaN", 0, "invalid_float"},
		{"+Inf", 0, "invalid_float"},
	} {
		t.Run(tc.in, func(t *testing.T) {
			got, code, _ := parseDecimalFloat(tc.in)
			if code != tc.code || math.Float64bits(got) != math.Float64bits(tc.want) {
				t.Fatalf("got %v (%x), %q; want %v (%x), %q", got, math.Float64bits(got), code, tc.want, math.Float64bits(tc.want), tc.code)
			}
		})
	}
}

func TestFloatParserRuntimeResults(t *testing.T) {
	p := source(t, t.TempDir(), "main.nutria", "pkg main\nimport (strconv, core/result)\nfun Main() {\n    Println(strconv.ParseFloat(\"9\") == 9.0)\n    Println(strconv.ParseFloat(\"9.8\") == 9.8)\n    Println(strconv.ParseFloat(\"-1e-400\"))\n    Println(result.Value(strconv.TryParseFloat(\"+1E-3\")))\n    Println(result.Code(strconv.TryParseFloat(\".5\")))\n    Println(result.Code(strconv.TryParseFloat(\"1e9999\")))\n}\n")
	var out bytes.Buffer
	if err := Run(p, &out); err != nil {
		t.Fatal(err)
	}
	if want := "true\ntrue\n-0\n0.001\ninvalid_float\nout_of_range\n"; out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestFloatParserFatalDiagnostics(t *testing.T) {
	for _, tc := range []struct{ call, want string }{
		{"ParseFloat(\".5\")", "expected signed decimal"},
		{"ParseFloat(\"1e9999\")", "outside the finite Float range"},
		{"TryParseFloat(1)", "expects String"},
		{"TryParseFloat()", "expects one String"},
	} {
		p := source(t, t.TempDir(), "main.nutria", "pkg main\nimport strconv\nfun Main() {\n    strconv."+tc.call+"\n}\n")
		var got *token.Diagnostic
		if err := Run(p, io.Discard); !errors.As(err, &got) || got.Code != token.NumericConversion || got.At.Line != 4 || !strings.Contains(got.Message, tc.want) {
			t.Fatalf("%s: unexpected diagnostic: %v", tc.call, err)
		}
	}
	// The input is syntactically valid, but long native scans still consume the step budget.
	p := source(t, t.TempDir(), "main.nutria", "pkg main\nimport strconv\nfun Main() {\n    strconv.TryParseFloat(\""+strings.Repeat("0", 4096)+"\")\n}\n")
	if err := RunWithOptions(p, io.Discard, RunOptions{MaxSteps: 32}); err == nil || !strings.Contains(err.Error(), "execution step limit exceeded") {
		t.Fatalf("expected a fatal step limit, got %v", err)
	}
}

func TestParseFloatInputSizeLimit(t *testing.T) {
	m := &machine{}
	var diagnostic *token.Diagnostic
	func() {
		defer func() { diagnostic, _ = recover().(*token.Diagnostic) }()
		parseFloatBuiltin("TryParseFloat", true)(m, token.Pos{File: "main.nutria", Line: 4}, []any{strings.Repeat("0", sourceLimit+1)})
	}()
	if diagnostic == nil || diagnostic.Code != token.NumericConversion || !strings.Contains(diagnostic.Message, "input exceeds 1 MiB") {
		t.Fatalf("expected fatal input size diagnostic, got %v", diagnostic)
	}
}

func TestCommonDecimalFloatParsesWithoutHeapAllocations(t *testing.T) {
	for _, input := range []string{"9", "9.8", "-0.5", "1e-3"} {
		if testing.AllocsPerRun(100, func() { parseDecimalFloat(input) }) != 0 {
			t.Fatalf("unexpected allocation for %q", input)
		}
	}
}
