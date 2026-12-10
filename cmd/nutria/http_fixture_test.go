package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineHTTPFixturesCLI(t *testing.T) {
	dir := t.TempDir()
	entry := filepath.Join(dir, "main.nutria")
	write := func(file, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("main.nutria", `pkg main
import (net/http, core/result, core/test)
fun Main() { http.TryGetJSON("https://example.com/items?page=2&limit=10") }
test "body" {
    let x = result.Value(http.TryGetJSON("https://example.com/items?page=2&limit=10"))
    x["x"] = 9
    test.Equal(result.Value(http.TryGetJSON("https://example.com/items?page=2&limit=10"))["x"], 1)
}
test "timeout" {
    test.ExpectError(http.TryGetJSON("https://example.com/items?page=2&limit=10"), "timeout")
}
test "wrong query order" {
    http.TryGetJSON("https://example.com/items?limit=10&page=2")
}
test "undeclared and redacted" {
    http.TryGetJSON("https://example.com/items?token=SYNTHETIC_QUERY_SECRET")
}
`)
	const url = "https://example.com/items?page=2&limit=10"
	write("body.json", `{"x":1}`)
	write(suiteManifest, `{"http":{"body":{"`+url+`":{"body_file":"body.json"}},"timeout":{"`+url+`":{"timeout":true}},"wrong query order":{"`+url+`":{"timeout":true}}}}`)
	run := func(flags ...string) (int, string, string) {
		var out, diag bytes.Buffer
		rc := runTestSuite(append(flags, entry), &out, &diag)
		return rc, out.String(), diag.String()
	}
	for _, name := range []string{"body", "timeout"} {
		if rc, out, diag := run("--match", name); rc != 0 || !strings.Contains(out, "1 passed, 0 failed") || diag != "" {
			t.Fatalf("%s: rc=%d, out=%q, diag=%q", name, rc, out, diag)
		}
	}
	for _, tc := range []struct {
		name string
		line int
	}{{"wrong query order", 13}, {"undeclared and redacted", 16}} {
		rc, out, diag := run("--diagnostic-format=json", "--match", tc.name)
		var row struct {
			Diagnostic wireDiagnostic
		}
		err := json.Unmarshal([]byte(out), &row)
		if rc != 1 || diag != "" || err != nil || row.Diagnostic.Code != "N5002" ||
			row.Diagnostic.Span == nil || int((*row.Diagnostic.Span)[0]) != tc.line ||
			!strings.Contains(row.Diagnostic.Message, "example.com/items") || strings.Contains(out, "SYNTHETIC_QUERY_SECRET") {
			t.Fatalf("%s: rc=%d, out=%q, diag=%q", tc.name, rc, out, diag)
		}
	}
	if rc, _, diag := run("--match", "undeclared and redacted"); rc != 1 ||
		!strings.Contains(diag, "main.nutria:16:") || strings.Contains(diag, "SYNTHETIC_QUERY_SECRET") {
		t.Fatalf("text redaction: rc=%d, diag=%q", rc, diag)
	}
	var out, diag bytes.Buffer
	if rc := runCLI([]string{entry}, &out, &diag); rc != 1 || !strings.Contains(diag.String(), "N3004") {
		t.Fatalf("fixtures must not apply during Run: rc=%d, diag=%q", rc, diag.String())
	}
	out.Reset()
	diag.Reset()
	if rc := runCLI([]string{"--test-fixture", "--allow-net=all", entry}, &out, &diag); rc != 1 || !strings.Contains(diag.String(), "N3004") {
		t.Fatalf("process fixtures must never use the network: rc=%d, diag=%q", rc, diag.String())
	}
	for _, tc := range []struct {
		manifest, want string
	}{
		{`{"http":{"body":{"` + url + `":{"body_file":"missing.json"}}}}`, "missing.json"},
		{`{"http":{"body":{"` + url + `":{"body_file":"../body.json"}}}}`, "unsafe HTTP fixture body path"},
		{`{"http":{"body":{"` + url + `":{"body_file":"body.json","timeout":true}}}}`, "exactly one"},
		{`{"http":{"body":{"` + url + `":{"timeot":true}}}}`, "unknown field"},
		{`{"http":{"typo":{"` + url + `":{"timeout":true}}}}`, "unknown test"},
	} {
		write(suiteManifest, tc.manifest)
		if rc, _, diag := run("--match", "body"); rc != 2 || !strings.Contains(diag, tc.want) {
			t.Fatalf("invalid fixture setup: rc=%d, diag=%q, want %q", rc, diag, tc.want)
		}
	}
}
