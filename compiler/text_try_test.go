package compiler

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestRecoverableTextReads(t *testing.T) {
	dir := t.TempDir()
	for name, contents := range map[string]string{
		"valid.txt":   "café\r\n\nlast",
		"invalid.txt": "first\n\xff\nnever\n",
		"empty.txt":   "",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	path := source(t, dir, "main.nutria", `pkg main
import io/text

fun load(path) {
    match text.TryLoad(path) {
        ok(value) { Println("loaded", Len(value)) }
        err(code, _) { Println(code) }
    }
}

fun walk(path) {
    for item := text.TryLines(path) {
        match item {
            ok(line) { Println("line:" + line) }
            err(code, _) { Println(code) }
        }
    }
}

fun Main() {
    load("valid.txt")
    load("missing.txt")
    load("invalid.txt")
    walk("valid.txt")
    walk("empty.txt")
    walk("missing.txt")
    walk("invalid.txt")
    let stream = text.TryLines("invalid.txt")
    for _ := stream { break }
    for item := stream {
        match item {
            ok(line) { Println(line) }
            err(code, _) { Println(code) }
        }
    }
}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil {
		t.Fatal(err)
	}
	want := "loaded 11\nnot_found\ninvalid_utf8\nline:café\nline:\nline:last\nnot_found\nline:first\ninvalid_utf8\nfirst\ninvalid_utf8\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

type readThenFail struct {
	reader *strings.Reader
	closed bool
}

func (f *readThenFail) Read(p []byte) (int, error) {
	if f.reader.Len() == 0 {
		return 0, errors.New("injected I/O error")
	}
	return f.reader.Read(p)
}
func (f *readThenFail) Close() error { f.closed = true; return nil }

func TestTryLinesTerminalReadFailure(t *testing.T) {
	file := &readThenFail{reader: strings.NewReader("first\nsecond\npartial")}
	var results []inputResult
	(&machine{}).readTryTextLines(textTryLines{path: "file.txt"}, file, func(r inputResult) bool {
		results = append(results, r)
		return false
	})
	if !file.closed || len(results) != 3 || results[0].value != "first" || results[1].value != "second" ||
		results[2].failure == nil || results[2].failure.code != "io_error" ||
		!strings.Contains(results[2].failure.message, "line 3") {
		t.Fatalf("unexpected traversal: closed=%v, results=%#v", file.closed, results)
	}
}

func TestRecoverableTextReadGuardrails(t *testing.T) {
	for _, tc := range []struct {
		code, want string
		line       int
	}{
		{`text.TryLoad("../secret.txt")`, "must not contain", 4},
		{`text.TryLines("../secret.txt")`, "must not contain", 4},
		{`text.TryLoad("big.txt")`, "byte limit", 4},
		{`let stream = text.TryLines("long.txt")
    for item := stream { Println(item) }`, "line limit", 4},
		{`let stream = text.TryLines("big.txt")
    for _ := stream {}`, "traversal limit", 4},
		{`text.WordCounts(text.TryLines("long.txt"))`, "got text result stream", 4},
	} {
		t.Run(tc.want+"/"+tc.code, func(t *testing.T) {
			dir := t.TempDir()
			for name, data := range map[string]string{
				"big.txt":  strings.Repeat(strings.Repeat("a", 1023)+"\n", 8193),
				"long.txt": strings.Repeat("a", textLineLimit+1),
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			p := source(t, dir, "main.nutria", "pkg main\nimport io/text\nfun Main() {\n    "+tc.code+"\n}\n")
			var diag *token.Diagnostic
			if err := Run(p, io.Discard); !errors.As(err, &diag) || diag.At.Line != tc.line || !strings.Contains(diag.Message, tc.want) {
				t.Fatalf("expected fatal %q at line %d; got %v", tc.want, tc.line, err)
			}
		})
	}
}

func TestRecoverableTextReadOutsideSymlinkIsFatal(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("do not read"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`text.TryLoad("linked.txt")`,
		"let stream = text.TryLines(\"linked.txt\")\n    for _ := stream {}",
	} {
		dir := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(dir, "linked.txt")); err != nil {
			t.Skipf("symlink unavailable: %v", err)
		}
		p := source(t, dir, "main.nutria", "pkg main\nimport io/text\nfun Main() {\n    "+body+"\n}\n")
		var diag *token.Diagnostic
		if err := Run(p, io.Discard); !errors.As(err, &diag) || diag.At.Line != 4 || !strings.Contains(diag.Message, "escapes the program directory") {
			t.Fatalf("expected fatal path-confinement diagnostic at call: %v", err)
		}
	}
}
