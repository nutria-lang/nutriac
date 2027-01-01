package compiler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func availabilityRequirements(t *testing.T, name string) map[string]any {
	t.Helper()
	return descriptorContract(t, name)["availability"].(map[string]any)["runtime_requirements"].(map[string]any)
}

func assertAvailabilityDiagnostic(t *testing.T, err error, code string) {
	t.Helper()
	var d *token.Diagnostic
	if !errors.As(err, &d) || d.Code != code {
		t.Fatalf("want %s, got %v", code, err)
	}
}

// The Playground uses RunWithSource in a JS/WASM executable. The WASI
// conformance lane also runs this witness, without relying on a fixed seed.
func TestNativeDescriptorSystemSeedAvailability(t *testing.T) {
	req := availabilityRequirements(t, "random.SystemSeed")
	for _, mode := range []string{"native_cli", "playground", "wasi", "repl"} {
		if req[mode] != "system_entropy" {
			t.Errorf("%s SystemSeed: %v", mode, req[mode])
		}
	}
	for _, mode := range []string{"tests", "embedded", "process_fixture", "sealed_workspace"} {
		if req[mode] != "unavailable" {
			t.Errorf("%s SystemSeed: %v", mode, req[mode])
		}
	}
	src := `pkg main
import random
fun Main() { Println(random.IntN(random.New(random.SystemSeed()), 1)) }
test "no entropy" { random.SystemSeed() }
`
	entry := source(t, t.TempDir(), "main.nutria", src)
	var out bytes.Buffer
	if err := RunWithSource(entry, &out); err != nil || out.String() != "0\n" {
		t.Fatalf("ordinary system entropy: %q, %v", out.String(), err)
	}
	repl, err := NewREPL(t.TempDir(), io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if err := repl.Eval("import random"); err != nil {
		t.Fatal(err)
	}
	if err := repl.Eval("random.IntN(random.New(random.SystemSeed()), 1)"); err != nil {
		t.Fatal(err)
	}
	assertAvailabilityDiagnostic(t, RunTest(entry, "no entropy", io.Discard), token.InvalidRandom)
	assertAvailabilityDiagnostic(t, RunWithOptions(entry, io.Discard, RunOptions{TestFixture: true}), token.InvalidRandom)
	assertAvailabilityDiagnostic(t, RunEmbedded(context.Background(), EmbeddedOptions{Source: src}), token.InvalidRandom)
}

// Validate denied execution contexts without reading host environment values,
// reading host time, or attempting a live network request.
func TestNativeDescriptorRestrictedAvailability(t *testing.T) {
	cases := []struct {
		qualified, pkg, call, code, denied string
	}{
		{"datetime.Now", "datetime", "datetime.Now()", token.ClockDenied, "unavailable"},
		{"env.Lookup", "os/env", "env.Lookup(\"NUTRIA_SYNTHETIC_UNGRANTED\")", token.InvalidEnvLookup, "unavailable"},
		{"http.TryGetJSON", "net/http", "http.TryGetJSON(\"https://example.invalid/\")", token.NetworkDenied, "no_live_network"},
	}
	for _, tc := range cases {
		t.Run(tc.qualified, func(t *testing.T) {
			req := availabilityRequirements(t, tc.qualified)
			for _, mode := range []string{"repl", "playground", "wasi", "process_fixture", "sealed_workspace"} {
				if req[mode] != tc.denied {
					t.Errorf("%s: got %v, want %s", mode, req[mode], tc.denied)
				}
			}
			if tc.pkg == "net/http" {
				if req["tests"] != "declared_fixture" {
					t.Fatalf("HTTP fixture availability: %v", req["tests"])
				}
			} else if req["tests"] != "unavailable" {
				t.Fatalf("test availability: %v", req["tests"])
			}
			repl, err := NewREPL(t.TempDir(), io.Discard)
			if err != nil {
				t.Fatal(err)
			}
			if err := repl.Eval("import " + tc.pkg); err != nil {
				t.Fatal(err)
			}
			assertAvailabilityDiagnostic(t, repl.Eval(tc.call), tc.code)
			src := "pkg main\nimport " + tc.pkg + "\nfun Main() { " + tc.call + " }\n"
			entry := source(t, t.TempDir(), "main.nutria", src)
			assertAvailabilityDiagnostic(t, RunWithSource(entry, io.Discard), tc.code)
			assertAvailabilityDiagnostic(t, RunWithOptions(entry, io.Discard, RunOptions{TestFixture: true}), tc.code)
			assertAvailabilityDiagnostic(t, RunEmbedded(context.Background(), EmbeddedOptions{Source: src}), tc.code)
		})
	}
}
