package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatCLI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.nutria")
	const raw = "pkg main\nimport io/text\nfun Main(){Println( text.Load(\"absent.txt\"), 1/0 ,unknown )}\n"
	const expected = "pkg main\nimport io/text\nfun Main() { Println(text.Load(\"absent.txt\"), 1 / 0, unknown) }\n"
	if err := os.WriteFile(path, []byte(raw), 0640); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, string, int) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		code := runCLI(append([]string{"fmt"}, args...), &stdout, &stderr)
		return stdout.String(), stderr.String(), code
	}
	read := func(want string) {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil || string(b) != want {
			t.Fatalf("file = %q, %v; want %q", b, err, want)
		}
	}
	out, stderr, code := run(path)
	if code != 0 || out != expected || stderr != "" {
		t.Fatalf("preview = %d, %q %q", code, out, stderr)
	}
	read(raw)

	out, stderr, code = run("--write", path)
	if code != 0 || out != "" || stderr != "" {
		t.Fatalf("write = %d, %q %q", code, out, stderr)
	}
	read(expected)
	stat, err := os.Stat(path)
	if err != nil || stat.Mode().Perm() != 0640 {
		t.Fatalf("write mode = %v, %v", stat, err)
	}
	_, _, code = run("--write", path)
	again, err := os.Stat(path)
	if code != 0 || err != nil || !os.SameFile(stat, again) || !stat.ModTime().Equal(again.ModTime()) {
		t.Fatal("already-formatted file must not be replaced")
	}

	if err := os.WriteFile(path, []byte(raw), 0640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0440); err != nil {
		t.Fatal(err)
	}
	out, stderr, code = run("--write", path)
	if code != 1 || out != "" || !strings.Contains(stderr, "read-only") {
		t.Fatalf("read-only file must be preserved: %d, %q %q", code, out, stderr)
	}
	read(raw)
	if err := os.Chmod(path, 0640); err != nil {
		t.Fatal(err)
	}

	const invalid = "pkg main\nfun Main(){ Println(1\n}"
	if err := os.WriteFile(path, []byte(invalid), 0640); err != nil {
		t.Fatal(err)
	}
	out, stderr, code = run("--write", "--diagnostic-format=json", path)
	var d wireDiagnostic
	if code != 1 || out != "" || json.Unmarshal([]byte(stderr), &d) != nil ||
		d.Code != "N1001" || d.Span == nil || (*d.Span)[0] != 2 || !strings.Contains(d.Message, "expected ')'") {
		t.Fatalf("invalid program = %d, %q %q", code, out, stderr)
	}
	read(invalid)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected temp files: %v, %v", entries, err)
	}

	link := filepath.Join(dir, "alias.nutria")
	if err := os.Symlink(path, link); err == nil {
		out, stderr, code = run("--write", link)
		if code != 1 || out != "" || !strings.Contains(stderr, "regular file") {
			t.Fatalf("symlink must be rejected: %d, %q %q", code, out, stderr)
		}
		read(invalid)
	}
}

func TestFormatReplacementRejectsChangedContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.nutria")
	if err := os.WriteFile(path, []byte("before"), 0600); err != nil {
		t.Fatal(err)
	}
	original, info, err := readFormatFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := replaceFormatFile(path, original, info, "formatted"); err == nil {
		t.Fatal("overwrote changes made after initial read")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "changed" {
		t.Fatalf("changed file was not preserved: %q, %v", data, err)
	}
}
