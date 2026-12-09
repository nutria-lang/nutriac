package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPropertyCLI(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "main.nutria")
	source := `pkg main
import core/test
fun Main() { Println("normal run") }
test "exact input"(n: Int) {
    if n == -9007199254740993 {
        test.Equal(n, 1)
    }
}
test "ordinary" { test.Equal(1, 1) }
`
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string, string) {
		t.Helper()
		var out, diag bytes.Buffer
		code := runTestSuite(append(args, path), &out, &diag)
		return code, out.String(), diag.String()
	}
	if rc, out, diag := run("--match", "exact input"); rc != 1 || !strings.Contains(diag, "counterexample: -9007199254740993 (seed 1)") ||
		!strings.Contains(diag, "--replay=-9007199254740993") || !strings.Contains(diag, "main.nutria:6:") || !strings.Contains(out, "0 passed, 1 failed") {
		t.Fatalf("rc=%d out=%q diag=%q", rc, out, diag)
	}
	rc, out, diag := run("--diagnostic-format=json", "--seed=18446744073709551615", "--match", "exact input", "--replay=-9007199254740993")
	var row struct {
		Status     string
		Property   struct{ Input, Seed string }
		Diagnostic wireDiagnostic
	}
	if rc != 1 || diag != "" || json.Unmarshal([]byte(out), &row) != nil || row.Status != "fail" ||
		row.Property.Input != "-9007199254740993" || row.Property.Seed != "18446744073709551615" ||
		row.Diagnostic.Code != "N5001" || row.Diagnostic.Span == nil || (*row.Diagnostic.Span)[0] != 6 {
		t.Fatalf("rc=%d out=%q diag=%q", rc, out, diag)
	}
	if rc, out, diag := run("--match", "exact input", "--replay=-9223372036854775808"); rc != 0 || diag != "" || !strings.Contains(out, "1 passed, 0 failed") {
		t.Fatalf("replay must skip other inputs: rc=%d out=%q diag=%q", rc, out, diag)
	}
	for _, args := range [][]string{
		{"--replay=0"}, {"--match", "ordinary", "--replay=0"},
		{"--match", "exact input", "--replay=9223372036854775808"},
		{"--match", "exact input", "--replay="},
		{"--match", "exact input", "--seed=18446744073709551616"},
	} {
		if rc, _, diag := run(args...); rc != 2 || diag == "" {
			t.Fatalf("invalid args %q: rc=%d diag=%q", args, rc, diag)
		}
	}
	if err := os.WriteFile(filepath.Join(root, suiteManifest), []byte(`{"fixtures":{"exact input":["missing.json"]}}`), 0600); err != nil {
		t.Fatal(err)
	}
	rc, out, diag = run("--diagnostic-format=json", "--match", "exact input")
	if rc != 1 || diag != "" || strings.Contains(out, `"property"`) || !strings.Contains(out, "missing.json") {
		t.Fatalf("fixture failure must not invent a counterexample: rc=%d out=%q diag=%q", rc, out, diag)
	}
	var normal, stderr bytes.Buffer
	if rc := runCLI([]string{path}, &normal, &stderr); rc != 0 || normal.String() != "normal run\n" || stderr.Len() != 0 {
		t.Fatalf("ordinary execution ran test config: rc=%d out=%q diag=%q", rc, normal.String(), stderr.String())
	}
}
