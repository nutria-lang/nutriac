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

func TestTextLinesLoop(t *testing.T) {
	root := t.TempDir()
	path := source(t, root, "sample.txt", "Café\r\n\n  spaced  \nlast\r")
	source(t, root, "empty.txt", "")
	entry := source(t, root, "main.nutria", textImports+`fun Main() {
  let unused = text.Lines("missing.txt")
  let lines = text.Lines("sample.txt")
  Println(First(lines))
  for line := lines {
    if line == "" { continue }
    Println(json.Dumps(line))
  }
  for line := lines { Println(line); break }
  for line := text.Lines("empty.txt") { Println("unexpected") }
}
fun First(lines) { for line := lines { ret line }; ret null }`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "Café\n\"Café\"\n\"  spaced  \"\n\"last\\r\"\nCafé\n" {
		t.Fatalf("output %q, error %v", out.String(), err)
	}

	// Revisit the same descriptor after changing its file while the
	// program runs. Its first pass used a different open file.
	entry = source(t, root, "main.nutria", textImports+`fun Main() {
  let lines = text.Lines("sample.txt")
  for line := lines { Println(line); break }
  for line := lines { Println(line) }
}`)
	out.Reset()
	swapped := false
	if err := Run(entry, writerFunc(func(p []byte) (int, error) {
		if !swapped {
			swapped = true
			if err := os.WriteFile(path, []byte("fresh\n\n"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		return out.Write(p)
	})); err != nil || out.String() != "Café\nfresh\n\n" {
		t.Fatalf("output %q, error %v", out.String(), err)
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestTextLinesLimits(t *testing.T) {
	maxLine := strings.Repeat("x", textLineLimit)
	fullFile := strings.Repeat(maxLine[:len(maxLine)-1]+"\n", textStreamLimit/textLineLimit)
	for _, tc := range []struct {
		name, input, body, output, wantError string
	}{
		{"max LF", maxLine + "\n", "Println(Len(line))", "65536\n", ""},
		{"max CRLF", maxLine + "\r\n", "Println(Len(line))", "65536\n", ""},
		{"max unterminated", maxLine, "Println(Len(line))", "65536\n", ""},
		{"oversize LF", maxLine + "x\n", "", "", "line 1 exceeds 65536 byte line limit"},
		{"oversize no LF", maxLine + "\r", "", "", "line 1 exceeds 65536 byte line limit"},
		{"measure in bytes", strings.Repeat("é", textLineLimit/2+1), "", "", "line 1 exceeds 65536 byte line limit"},
		{"max file", fullFile, "", "128\n", ""},
		{"exact bytes without final LF", fullFile[:len(fullFile)-1] + "x", "", "128\n", ""},
		{"over max file", fullFile + "x", "", "", "exceeds 8388608 byte traversal limit at line 129"},
		{"early exit over max file", fullFile + "x", "break", "0\n", ""},
		{"blank lines", "\n\r\n", "Println(Len(line))", "0\n0\n", ""},
		{"invalid UTF8 keeps output", "good\n\xff\n", "Println(line)", "good\n", "line 2 is not valid UTF-8"},
		{"step budget", "abc\n", "for i := 1..999990 {}; text.Words(line)", "", "execution step limit exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			source(t, root, "fixture.txt", tc.input)
			body, tail := tc.body, ""
			if body == "" || body == "break" {
				tail = "; Println(count)"
				if body == "" {
					body = "count = count + 1"
				}
			}
			entry := source(t, root, "main.nutria", textImports+
				`fun Main() { let count = 0; for line := text.Lines("fixture.txt") { `+body+` }`+tail+` }`)
			var out bytes.Buffer
			err := Run(entry, &out)
			if out.String() != tc.output || (tc.wantError == "" && err != nil) ||
				(tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError))) {
				t.Fatalf("output %q, error %v; want %q and %q", out.String(), err, tc.output, tc.wantError)
			}
		})
	}
}

func TestTextLinesOpenAndBindingErrors(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	source(t, other, "outside.txt", "outside")
	source(t, root, "inside/ok.txt", "inside\n")
	if err := os.Symlink(other, filepath.Join(root, "external")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ body, errorText string }{
		{`let lines = text.Lines("../bad.txt")`, "must not contain"},
		{`let lines = text.Lines(1)`, "expects a string path"},
		{`for i, line := text.Lines("missing.txt") {}`, "takes one binding"},
		{`for line := text.Lines("missing.txt") {}`, "file not found"},
		{`for line := text.Lines("inside") {}`, "expected a regular file"},
		{`for line := text.Lines("external/outside.txt") {}`, "escapes the program directory"},
		{`Println(json.Dumps(text.Lines("inside/ok.txt")))`, "text line stream"},
	} {
		entry := source(t, root, "main.nutria", textImports+"fun Main() { "+tc.body+" }")
		err := Run(entry, io.Discard)
		if err == nil || !strings.Contains(err.Error(), tc.errorText) {
			t.Errorf("%s: got %v, want %q", tc.body, err, tc.errorText)
		}
	}
}

type trackedLines struct {
	io.Reader
	closes int
}

func (f *trackedLines) Close() error { f.closes++; return nil }

type readError struct{}

func (readError) Read([]byte) (int, error) { return 0, errors.New("synthetic read failure") }

func TestTextLinesClosesOnAllExits(t *testing.T) {
	for _, tc := range []struct {
		name, input, wantError string
		stop, failBody         bool
	}{
		{"EOF", "one\ntwo", "", false, false},
		{"early loop exit", "one\ntwo", "", true, false},
		{"body failure", "one\ntwo", "body failed", false, true},
		{"read failure", "one\npartial", "cannot read \"fixture.txt\" at line 2", false, false},
		{"invalid UTF-8", "one\n\xff", "line 2 is not valid UTF-8", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reader io.Reader = strings.NewReader(tc.input)
			if tc.name == "read failure" {
				reader = io.MultiReader(reader, readError{})
			}
			file := &trackedLines{Reader: reader}
			var lines []string
			m := &machine{}
			var got any
			func() {
				defer func() { got = recover() }()
				m.readTextLines(token.Pos{}, "fixture.txt", file, func(line string) bool {
					lines = append(lines, line)
					if tc.failBody {
						m.fail(token.Pos{}, "body failed")
					}
					return tc.stop
				})
			}()
			wantLines := "one"
			if tc.name == "EOF" {
				wantLines = "one,two"
			}
			if file.closes != 1 || strings.Join(lines, ",") != wantLines {
				t.Fatalf("closes=%d lines=%q want %q", file.closes, lines, wantLines)
			}
			if tc.wantError == "" {
				if got != nil {
					t.Fatalf("unexpected failure: %v", got)
				}
			} else if e, ok := got.(error); !ok || !strings.Contains(e.Error(), tc.wantError) {
				t.Fatalf("failure=%v want %q", got, tc.wantError)
			}
		})
	}
}
