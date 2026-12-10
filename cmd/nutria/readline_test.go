package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadLineCLI(t *testing.T) {
	const preamble = "pkg main\nimport io/text\n"
	for _, tt := range []struct {
		name, program, input, output, diagnostic string
	}{
		{"blank CRLF and final line", `fun Main() { Println("["+text.ReadLine()+"]"); Println(text.ReadLine()); Println(text.ReadLine()) }`, "\r\ncafé\r\nlast", "[]\ncafé\nlast\n", ""},
		{"header and remaining records", `fun Main() { Println(text.ReadLine()); for record := text.StdinLines() { Println(record) } }`, "header\none\ntwo\n", "header\none\ntwo\n", ""},
		{"resume after break", `fun Main() { for line := text.StdinLines() { break }; Println(text.ReadLine()) }`, "skip\nkeep\n", "keep\n", ""},
		{"non-stdin loop", `fun Main() { for n := [1, 2] { Println(text.ReadLine()) } }`, "one\ntwo\n", "one\ntwo\n", ""},
		{"nested through helper", "fun Next() { text.ReadLine() }\nfun Main() { for line := text.StdinLines() { Next() } }", "one\ntwo\n", "", "another stdin reader is active"},
		{"EOF", `fun Main() { text.ReadLine() }`, "", "", "end of input; expected one line"},
		{"EOF after final line", `fun Main() { Println(text.ReadLine()); text.ReadLine() }`, "last", "last\n", "end of input; expected one line"},
		{"no output side effect", `fun Main() { text.ReadLine() }`, "one\n", "", ""},
		{"no prompt argument", `fun Main() { text.ReadLine("prompt") }`, "one\n", "", "expected no arguments"},
		{"invalid UTF-8", `fun Main() { text.ReadLine(); text.ReadLine() }`, "one\n\xff\n", "", "stdin line 2 is not valid UTF-8"},
		{"oversized line", `fun Main() { text.ReadLine() }`, strings.Repeat("x", (64<<10)+1) + "\n", "", "stdin line 1 exceeds 65536 byte line limit"},
		{"shared byte limit", `fun Main() { text.ReadLine(); for line := text.StdinLines() {} }`, strings.Repeat(strings.Repeat("x", (64<<10)-1)+"\n", 128) + "x", "", "exceeds 8388608 byte traversal limit at line 129"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "main.nutria")
			if err := os.WriteFile(path, []byte(preamble+tt.program+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			code := runCLIWithInput([]string{path}, strings.NewReader(tt.input), &stdout, &stderr)
			if stdout.String() != tt.output {
				t.Fatalf("stdout=%q, want %q; stderr=%q", stdout.String(), tt.output, stderr.String())
			}
			if tt.diagnostic == "" {
				if code != 0 || stderr.Len() != 0 {
					t.Fatalf("code=%d, stderr=%q", code, stderr.String())
				}
				return
			}
			if code != 1 || !strings.Contains(stderr.String(), "N3013") || !strings.Contains(stderr.String(), tt.diagnostic) {
				t.Fatalf("code=%d, stderr=%q", code, stderr.String())
			}
			if tt.name == "nested through helper" && (!strings.Contains(stderr.String(), "main.nutria:3:") || !strings.Contains(stderr.String(), "text.ReadLine:")) {
				t.Fatalf("missing precise nested-call diagnostic: %s", stderr.String())
			}
		})
	}
}

func TestReadLineGuardsAndPrompt(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.nutria")
	if err := os.WriteFile(path, []byte(`pkg main
import io/text
fun Main() {
    Print("Enter your age: ")
    let age = text.ReadLine()
    Println(age)
}
test "no host stdin" { text.ReadLine() }
`), 0600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	in := readLineBeforeInput{check: func() {
		if stdout.String() != "Enter your age: " {
			t.Errorf("prompt not visible before read: %q", stdout.String())
		}
	}, Reader: strings.NewReader("25\n")}
	if code := runCLIWithInput([]string{path}, in, &stdout, &stderr); code != 0 || stdout.String() != "Enter your age: 25\n" || stderr.Len() != 0 {
		t.Fatalf("code=%d, stdout=%q, stderr=%q", code, stdout.String(), stderr.String())
	}
	for _, args := range [][]string{{"--test-fixture", path}, {"test", path}} {
		stdout.Reset()
		stderr.Reset()
		if code := runCLIWithInput(args, stdinTrap{}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "N3013") {
			t.Fatalf("%v: code=%d, stderr=%q", args, code, stderr.String())
		}
	}
	stdout.Reset()
	stderr.Reset()
	if code := runCLIWithInput([]string{path}, stdinReadFailure{}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "N3013") || !strings.Contains(stderr.String(), "cannot read stdin at line 1") {
		t.Fatalf("code=%d, stderr=%q", code, stderr.String())
	}
}

type readLineBeforeInput struct {
	io.Reader
	check func()
}

func (r readLineBeforeInput) Read(p []byte) (int, error) {
	r.check()
	return r.Reader.Read(p)
}
