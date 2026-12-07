package compiler

import (
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

func (m *machine) loadJSONResult(at token.Pos, args []any, name string) inputResult {
	if len(args) != 1 {
		m.fail(at, "%s expects one relative path", name)
	}
	path, ok := args[0].(string)
	if !ok {
		m.fail(at, "%s expects a string path", name)
	}
	return captureInput(func() any {
		data := m.readInputFile(at, path)
		if !utf8.Valid(data) {
			failInput("invalid_json", "JSON must be valid UTF-8")
		}
		return m.decodeJSON(at, data)
	})
}
