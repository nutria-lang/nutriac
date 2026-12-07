package compiler

import (
	"bufio"
	"errors"
	"io"
	"os"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

const (
	textLineLimit   = 64 << 10
	textStreamLimit = 8 << 20
)

// A replayable description, not an open file or a materialized collection.
type textLines struct{ path string }

func (m *machine) loopTextLines(at token.Pos, lines textLines, each func(string) bool) {
	f := captureInput(func() any {
		return m.openInputFile(at, lines.path, 0)
	}).requireValue(m, at).(*os.File)
	m.readTextLines(at, lines.path, f, each)
}

func (m *machine) readTextLines(at token.Pos, path string, f io.ReadCloser, each func(string) bool) {
	defer f.Close()
	// Include room for CRLF and read at most one byte beyond the total
	// limit, so a file that ends exactly at the limit is still valid.
	r := bufio.NewReaderSize(io.LimitReader(f, textStreamLimit+1), textLineLimit+2)
	total := 0
	for n := 1; ; n++ {
		raw, err := r.ReadSlice('\n')
		total += len(raw)
		if total > textStreamLimit {
			m.fail(at, "text.Lines: %q exceeds %d byte traversal limit at line %d", path, textStreamLimit, n)
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			m.fail(at, "text.Lines: %q line %d exceeds %d byte line limit", path, n, textLineLimit)
		case errors.Is(err, io.EOF) && len(raw) == 0:
			return
		case err != nil && !errors.Is(err, io.EOF):
			m.fail(at, "text.Lines: cannot read %q at line %d", path, n)
		}

		line := raw
		if len(line) > 0 && line[len(line)-1] == '\n' {
			line = line[:len(line)-1]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
		}
		if len(line) > textLineLimit {
			m.fail(at, "text.Lines: %q line %d exceeds %d byte line limit", path, n, textLineLimit)
		}
		if !utf8.Valid(line) {
			m.fail(at, "text.Lines: %q line %d is not valid UTF-8", path, n)
		}
		if each(string(line)) || err != nil {
			return
		}
	}
}
