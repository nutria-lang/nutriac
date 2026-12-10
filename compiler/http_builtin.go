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
		if m.testing {
			return captureInput(func() any { return m.requestTestJSON(at, raw) })
		}
		if m.testFixture {
			networkDenied(at, "http.TryGetJSON: live network access is unavailable during tests")
		}
		return captureInput(func() any { return m.requestJSON(at, raw) })
	}}}
}

func networkDenied(at token.Pos, message string) {
	panic(&token.Diagnostic{At: at, Code: token.NetworkDenied, Message: message})
}

func (m *machine) requestTestJSON(at token.Pos, raw string) any {
	response, found := m.httpTests.byURL[raw]
	if !found {
		panic(&token.Diagnostic{At: at, Code: token.MissingHTTPFixture,
			Message: "http.TryGetJSON: no HTTP fixture for " + httpTestURL(raw),
			Hint:    "Declare this exact URL for the current test, including its query parameters."})
	}
	if response.timeout {
		failInput("timeout", "HTTPS request timed out")
	}
	return m.decodeJSON(at, response.body)
}
