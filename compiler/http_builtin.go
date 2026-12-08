package compiler

import "github.com/nutria-lang/nutriac/token"

func httpModule() *module {
	return &module{name: "http", native: map[string]builtin{"TryGetJSON": func(m *machine, at token.Pos, args []any) any {
		if len(args) != 1 {
			m.fail(at, "http.TryGetJSON expects one URL string")
		}
		raw, ok := args[0].(string)
		if !ok {
			m.fail(at, "http.TryGetJSON expects a URL string")
		}
		return captureInput(func() any { return m.requestJSON(at, raw) })
	}}}
}

func networkDenied(at token.Pos, message string) {
	panic(&token.Diagnostic{At: at, Code: token.NetworkDenied, Message: message})
}
