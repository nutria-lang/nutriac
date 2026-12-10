package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type stdinTrap struct{}

func (stdinTrap) Read([]byte) (int, error) { panic("stdin must not be read") }

type stdinReadFailure struct{}

func (stdinReadFailure) Read([]byte) (int, error) { return 0, errors.New("broken stream") }

type stdinTracked struct {
	io.Reader
	closed bool
}

func (s *stdinTracked) Close() error { s.closed = true; return nil }

func TestStdinLinesCLI(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "main.nutria")
	run := func(source string, in io.Reader, flags ...string) (int, string, string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		var out, diag bytes.Buffer
		code := runCLIWithInput(append(flags, path), in, &out, &diag)
		return code, out.String(), diag.String()
	}
	t.Run("sequential loops resume after break and return, with persistent EOF", func(t *testing.T) {
		in := &stdinTracked{Reader: strings.NewReader("header\r\nfirst\n\nlast🌱")}
		code, out, diag := run(`pkg main
import io/text
fun Header(lines) {
    for line := lines { ret line }
}
fun Main() {
    let stream = text.StdinLines()
    Println(Header(stream))
    for line := text.StdinLines() {
        Println(line)
        break
    }
    for line := stream { Println("next:", line) }
    for line := text.StdinLines() { Println("unexpected extra line") }
}
`, in)
		if code != 0 || out != "header\nfirst\nnext: \nnext: last🌱\n" || diag != "" || in.closed {
			t.Fatalf("code=%d, out=%q, diag=%q, closed=%v", code, out, diag, in.closed)
		}
	})
	t.Run("word counter consumes the same reader", func(t *testing.T) {
		code, out, diag := run(`pkg main
import (io/text, enc/json)
fun Main() {
    for header := text.StdinLines() { break }
    Println(json.Dumps(text.WordCounts(text.StdinLines(), "lower")))
}
`, strings.NewReader("HEADER\nTea tea\ncafé\n"))
		if code != 0 || out != "{\"café\":1,\"tea\":2}\n" || diag != "" {
			t.Fatalf("code=%d, out=%q, diag=%q", code, out, diag)
		}
	})
	for _, tc := range []struct {
		name, stmt, input, want string
	}{
		{"nested call", "text.StdinLines()", "one\ntwo\n", "another stdin reader is active"},
		{"nested alias", "for other := stream { Println(other) }", "one\ntwo\n", "another stdin reader is active"},
		{"nested consumer", "text.WordCounts(stream)", "one\ntwo\n", "another stdin reader is active"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, diag := run("pkg main\nimport io/text\nfun Main() {\n    let stream = text.StdinLines()\n    for line := stream {\n        "+tc.stmt+"\n    }\n}\n", strings.NewReader(tc.input))
			if code != 1 || out != "" || !strings.Contains(diag, "main.nutria:6:") ||
				!strings.Contains(diag, "N3013") || !strings.Contains(diag, tc.want) {
				t.Fatalf("code=%d, out=%q, diag=%q", code, out, diag)
			}
		})
	}
	t.Run("read errors keep physical line numbers after break", func(t *testing.T) {
		const src = `pkg main
import io/text
fun Main() {
    for line := text.StdinLines() { break }
    for line := text.StdinLines() { Println(line) }
}
`
		code, _, diag := run(src, io.MultiReader(strings.NewReader("header\n"), stdinReadFailure{}))
		if code != 1 || !strings.Contains(diag, "N3013") || !strings.Contains(diag, "cannot read stdin at line 2") {
			t.Fatalf("code=%d, diag=%q", code, diag)
		}
		code, _, diag = run(src, strings.NewReader("header\n\xff\n"))
		if code != 1 || !strings.Contains(diag, "stdin line 2 is not valid UTF-8") {
			t.Fatalf("code=%d, diag=%q", code, diag)
		}
		code, _, diag = run(src, strings.NewReader("header\n"+strings.Repeat("x", (64<<10)+1)+"\n"))
		if code != 1 || !strings.Contains(diag, "stdin line 2 exceeds 65536 byte line limit") {
			t.Fatalf("code=%d, diag=%q", code, diag)
		}
	})
	t.Run("total byte limit is not reset on the second loop", func(t *testing.T) {
		const src = `pkg main
import io/text
fun Main() {
    for line := text.StdinLines() { break }
    let count = 0
    for line := text.StdinLines() { count += 1 }
    Println(count)
}
`
		input := strings.Repeat(strings.Repeat("x", (64<<10)-1)+"\n", 128)
		code, out, diag := run(src, strings.NewReader(input))
		if code != 0 || out != "127\n" || diag != "" {
			t.Fatalf("code=%d, out=%q, diag=%q", code, out, diag)
		}
		code, out, diag = run(src, strings.NewReader(input+"x"))
		if code != 1 || out != "" || !strings.Contains(diag, "exceeds 8388608 byte traversal limit at line 129") {
			t.Fatalf("code=%d, out=%q, diag=%q", code, out, diag)
		}
	})
	t.Run("no eager reads or test input leaks", func(t *testing.T) {
		const src = `pkg main
import io/text
fun Main() { let unused = text.StdinLines() }
test "stdin is blocked" { text.StdinLines() }
`
		for _, flags := range [][]string{nil, {"--check"}} {
			if code, _, diag := run(src, stdinTrap{}, flags...); code != 0 || diag != "" {
				t.Fatalf("code=%d, diag=%q", code, diag)
			}
		}
		if code, _, diag := run(src, stdinTrap{}, "--test-fixture"); code != 1 || !strings.Contains(diag, "N3013") {
			t.Fatalf("code=%d, diag=%q", code, diag)
		}
		var out, diag bytes.Buffer
		if code := runCLIWithInput([]string{"test", path}, stdinTrap{}, &out, &diag); code != 1 || !strings.Contains(diag.String(), "N3013") {
			t.Fatalf("code=%d, out=%q, diag=%q", code, out.String(), diag.String())
		}
	})
}
