package compiler

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

func textModule() *module {
	return &module{name: "text", native: map[string]builtin{
		"Lines": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 1 {
				m.fail(at, "text.Lines expects one relative path")
			}
			path, ok := args[0].(string)
			if !ok {
				m.fail(at, "text.Lines expects a string path")
			}
			m.relativeParts(path, at)
			return textLines{path: path}
		},
		"Load": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 1 {
				m.fail(at, "text.Load expects one relative path")
			}
			path, ok := args[0].(string)
			if !ok {
				m.fail(at, "text.Load expects a string path")
			}
			return captureInput(func() any {
				data := m.readInputFile(at, path)
				if !utf8.Valid(data) {
					m.fail(at, "text input must be valid UTF-8")
				}
				return string(data)
			}).requireValue(m, at)
		},
		"WordCounts": (*machine).textWordCounts,
		"Repeat":     (*machine).repeatText,
		"Words": func(m *machine, at token.Pos, args []any) any {
			s := m.textArgument(at, "text.Words", args)
			out := &list{}
			m.scanWordRuns(at, s, true, func(word string) {
				out.items = append(out.items, word)
			})
			return out
		},
		"Lower": func(m *machine, at token.Pos, args []any) any {
			s := m.textArgument(at, "text.Lower", args)
			m.charge(at, utf8.RuneCountInString(s))
			out := strings.ToLower(s)
			if len(out) > sourceLimit {
				m.fail(at, "text.Lower output exceeds size limit")
			}
			return out
		},
	}}
}

func (m *machine) textArgument(at token.Pos, name string, args []any) string {
	if len(args) != 1 {
		m.fail(at, "%s expects one string", name)
	}
	s, ok := args[0].(string)
	if !ok {
		m.fail(at, "%s expects a string", name)
	}
	if len(s) > sourceLimit {
		m.fail(at, "%s input exceeds size limit", name)
	}
	return s
}

// scanWordRuns emits slices of s without materializing an intermediate list.
// text.Words preserves its original per-rune charge; WordCounts meters separately.
func (m *machine) scanWordRuns(at token.Pos, s string, meterRunes bool, emit func(string)) {
	start := -1
	for i, r := range s {
		if meterRunes {
			m.step(at)
		}
		if unicode.IsLetter(r) || (start >= 0 && unicode.IsMark(r)) {
			if start < 0 {
				start = i
			}
		} else if start >= 0 {
			emit(s[start:i])
			start = -1
		}
	}
	if start >= 0 {
		emit(s[start:])
	}
}

func (m *machine) repeatText(at token.Pos, args []any) any {
	fail := func(format string, args ...any) {
		panic(&token.Diagnostic{At: at, Code: token.InvalidRepeat, Message: "text.Repeat: " + fmt.Sprintf(format, args...)})
	}
	if len(args) != 2 {
		fail("expected a String and an Int count")
	}
	s, ok := args[0].(string)
	count, countOK := args[1].(int64)
	if !ok || !countOK {
		fail("expected a String and an Int count, got %s and %s", typeName(args[0]), typeName(args[1]))
	}
	if count < 0 {
		fail("count must be non-negative; got %d", count)
	}
	if count == 0 || len(s) == 0 {
		return ""
	}
	// Divide first; count can be MaxInt and the interpreter may be Wasm32.
	if count > int64(sourceLimit/len(s)) {
		fail("output exceeds 1 MiB")
	}
	size := len(s) * int(count)
	// Meter produced bytes while leaving a single 1 MiB result usable.
	m.charge(at, (size+15)/16)
	return strings.Repeat(s, int(count))
}
