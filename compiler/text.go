package compiler

import (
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
