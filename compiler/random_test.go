package compiler

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestRandomStableVectors(t *testing.T) {
	filename := source(t, t.TempDir(), "main.nutria", `pkg main
import random
fun Main() {
    for seed := [42, 0, -1, -9223372036854775808] {
        let rng = random.New(seed)
        let alias = rng
        Println(draw(alias, 6), draw(rng, 6), draw(alias, 1), draw(rng, 6),
            draw(alias, 4611686018427387905), draw(rng, 9223372036854775807), draw(alias, 6))
    }
    let first = random.New(42)
    let second = random.New(42)
    Println(draw(first, 6), draw(first, 6), draw(first, 6), draw(second, 6))
}
fun draw(rng, n) { ret random.IntN(rng, n) }
`)
	const want = "1 1 0 0 2180923070380825347 4028864712777624925 2\n" +
		"1 0 0 4 1426408582835774185 3207296026000306913 2\n" +
		"2 3 0 0 3792109150608058796 5989134109488233268 1\n" +
		"1 2 0 1 972331283321964030 404652570484099940 1\n1 1 0 1\n"
	var out bytes.Buffer
	if err := Run(filename, &out); err != nil || out.String() != want {
		t.Fatalf("got %q, %v; want %q", out.String(), err, want)
	}
}

func TestRandomSystemSeed(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
import (random, core/test)
fun Main() { Println(random.IntN(random.New(seed()), 1)) }
fun seed() { ret random.SystemSeed() }
test "ordinary" { seed() }
test "property"(n: Int) { seed() }
`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "0\n" {
		t.Fatalf("normal run must be able to use entropy; got %q, %v", out.String(), err)
	}
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{"ordinary", func() error { return RunTest(entry, "ordinary", io.Discard) }},
		{"property", func() error { return RunTest(entry, "property", io.Discard) }},
		{"process fixture", func() error { return RunWithOptions(entry, io.Discard, RunOptions{TestFixture: true}) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d *token.Diagnostic
			err := tc.run()
			if !errors.As(err, &d) || d.Code != token.InvalidRandom || d.At.Line != 4 ||
				!strings.Contains(d.Message, "not available in tests") {
				t.Fatalf("expected entropy diagnostic at helper call site, got %v", err)
			}
		})
	}
}

func TestRandomInvalidBoundsDoNotAdvanceREPL(t *testing.T) {
	var out bytes.Buffer
	repl, err := NewREPL(t.TempDir(), &out)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"import random", "let rng = random.New(42)"} {
		if err := repl.Eval(line); err != nil {
			t.Fatal(err)
		}
	}
	for _, line := range []string{
		"random.New()", "random.New(4.0)", "random.SystemSeed(1)",
		"random.IntN(rng)", "random.IntN(0, 6)", "random.IntN(rng, 0)",
		"random.IntN(rng, -1)", "random.IntN(rng, 2.0)",
	} {
		var d *token.Diagnostic
		if err := repl.Eval(line); !errors.As(err, &d) || d.Code != token.InvalidRandom || d.At.Line != 1 {
			t.Fatalf("%s: expected call-site diagnostic, got %v", line, err)
		}
	}
	for _, line := range []string{"random.IntN(rng, 6)", "random.IntN(rng, 6)", "random.IntN(rng, 6)"} {
		if err := repl.Eval(line); err != nil {
			t.Fatal(err)
		}
	}
	if out.String() != "1\n1\n0\n" {
		t.Fatalf("invalid calls must not consume a draw, got %q", out.String())
	}
}
