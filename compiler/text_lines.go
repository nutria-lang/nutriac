package compiler

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

const (
	textLineLimit   = 64 << 10
	textStreamLimit = 8 << 20
)

// File streams are replayable paths. A stdin stream is a handle to the one
// forward-only reader owned by the current interpreter, not a new reader.
type textLines struct {
	path  string
	stdin bool
}

type textLineReader struct {
	reader *bufio.Reader
	total  int
	line   int
	eof    bool
}

func newTextLineReader(r io.Reader) *textLineReader {
	// Include room for CRLF and read at most one byte beyond the total
	// limit, so a stream that ends exactly at the limit is still valid.
	return &textLineReader{reader: bufio.NewReaderSize(io.LimitReader(r, textStreamLimit+1), textLineLimit+2)}
}

func stdinError(at token.Pos, message string) {
	panic(&token.Diagnostic{At: at, Code: token.InvalidStdin, Message: "text.StdinLines: " + message})
}

func (m *machine) requireStdin(at token.Pos) {
	if runtime.GOOS == "js" || runtime.GOOS == "wasip1" || m.input == nil || m.testing || m.testFixture {
		stdinError(at, "stdin is available only in a native script run, not in tests, the REPL, or the playground")
	}
	if m.stdinActive {
		stdinError(at, "another stdin reader is active")
	}
}

func (m *machine) loopTextLines(at token.Pos, lines textLines, each func(string) bool) {
	if lines.stdin {
		m.requireStdin(at)
		if m.stdin == nil {
			m.stdin = newTextLineReader(m.input)
		}
		m.stdinActive = true
		defer func() { m.stdinActive = false }()
		m.stdin.walk("stdin", func(format string, args ...any) {
			stdinError(at, fmt.Sprintf(format, args...))
		}, each)
		return
	}
	f := captureInput(func() any {
		return m.openInputFile(at, lines.path, 0)
	}).requireValue(m, at).(*os.File)
	m.readTextLines(at, lines.path, f, each)
}

func (m *machine) readTextLines(at token.Pos, path string, f io.ReadCloser, each func(string) bool) {
	defer f.Close()
	newTextLineReader(f).walk(strconv.Quote(path), func(format string, args ...any) {
		m.fail(at, "text.Lines: %s", fmt.Sprintf(format, args...))
	}, each)
}

func (r *textLineReader) walk(subject string, fail func(string, ...any), each func(string) bool) {
	for !r.eof {
		raw, err := r.reader.ReadSlice('\n')
		r.total += len(raw)
		n := r.line + 1
		if r.total > textStreamLimit {
			fail("%s exceeds %d byte traversal limit at line %d", subject, textStreamLimit, n)
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			fail("%s line %d exceeds %d byte line limit", subject, n, textLineLimit)
		case errors.Is(err, io.EOF):
			r.eof = true
			if len(raw) == 0 {
				return
			}
		case err != nil:
			fail("cannot read %s at line %d", subject, n)
		}
		line := raw
		if len(line) > 0 && line[len(line)-1] == '\n' {
			line = line[:len(line)-1]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
		}
		if len(line) > textLineLimit {
			fail("%s line %d exceeds %d byte line limit", subject, n, textLineLimit)
		}
		if !utf8.Valid(line) {
			fail("%s line %d is not valid UTF-8", subject, n)
		}
		r.line = n
		if each(string(line)) {
			return
		}
	}
}
