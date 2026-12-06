package compiler

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"strconv"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

func jsonModule() *module {
	return &module{name: "json", native: map[string]builtin{
		"Load": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 1 {
				m.fail(at, "json.Load expects one relative path")
			}
			path, ok := args[0].(string)
			if !ok {
				m.fail(at, "json.Load expects a string path")
			}
			data := m.boundedRead(m.inside(m.root, path, at), sourceLimit, at)
			if !utf8.Valid(data) {
				m.fail(at, "JSON must be valid UTF-8")
			}
			return m.decodeJSON(at, data)
		},
		"Loads": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 1 {
				m.fail(at, "json.Loads expects one string")
			}
			s, ok := args[0].(string)
			if !ok {
				m.fail(at, "json.Loads expects a string")
			}
			return m.decodeJSON(at, []byte(s))
		},
		"Dumps": func(m *machine, at token.Pos, args []any) any {
			if len(args) != 1 {
				m.fail(at, "json.Dumps expects one value")
			}
			var bytesBudget = sourceLimit
			data, err := json.Marshal(m.jsonValue(at, args[0], 0, &bytesBudget))
			if err != nil {
				m.fail(at, "cannot encode JSON: %v", err)
			}
			if len(data) > sourceLimit {
				m.fail(at, "JSON output exceeds size limit")
			}
			return string(data)
		},
	}}
}
func (m *machine) decodeJSON(at token.Pos, data []byte) any {
	if len(data) > sourceLimit {
		m.fail(at, "JSON input exceeds size limit")
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	value := m.jsonRead(at, dec, 0)
	if _, err := dec.Token(); err != io.EOF {
		m.fail(at, "unexpected content after the JSON value")
	}
	return value
}
func (m *machine) jsonRead(at token.Pos, dec *json.Decoder, depth int) any {
	m.step(at)
	if depth > 128 {
		m.fail(at, "JSON nesting limit exceeded")
	}
	value, err := dec.Token()
	if err != nil {
		m.fail(at, "invalid JSON: %v", err)
	}
	switch v := value.(type) {
	case json.Delim:
		switch v {
		case '[':
			out := list{}
			for dec.More() {
				out = append(out, m.jsonRead(at, dec, depth+1))
			}
			end, err := dec.Token()
			if err != nil || end != json.Delim(']') {
				m.fail(at, "invalid JSON array")
			}
			return out
		case '{':
			out := newOrdered(false)
			for dec.More() {
				key, err := dec.Token()
				s, ok := key.(string)
				if err != nil || !ok {
					m.fail(at, "invalid JSON object key")
				}
				if _, ok := out.items[s]; ok {
					m.fail(at, "duplicate JSON object key")
				}
				out.put(s, m.jsonRead(at, dec, depth+1))
			}
			end, err := dec.Token()
			if err != nil || end != json.Delim('}') {
				m.fail(at, "invalid JSON object")
			}
			return out
		}
		m.fail(at, "invalid JSON delimiter")
	case json.Number:
		if bytes.ContainsAny([]byte(v.String()), ".eE") {
			f, err := strconv.ParseFloat(v.String(), 64)
			if err != nil || math.IsInf(f, 0) {
				m.fail(at, "JSON number is out of range")
			}
			return f
		}
		i, err := v.Int64()
		if err != nil {
			m.fail(at, "JSON integer is out of range")
		}
		return i
	default:
		return value
	}
	return nil
}
func (m *machine) jsonValue(at token.Pos, v any, depth int, budget *int) any {
	m.step(at)
	if depth > 128 {
		m.fail(at, "JSON nesting limit exceeded")
	}
	*budget -= 8
	if s, ok := v.(string); ok {
		*budget -= len(s)
	}
	if *budget < 0 {
		m.fail(at, "JSON value exceeds size limit")
	}
	switch x := v.(type) {
	case nil, bool, int64, float64, string:
		return x
	case list:
		out := make([]any, len(x))
		for i, y := range x {
			out[i] = m.jsonValue(at, y, depth+1, budget)
		}
		return out
	case *ordered:
		if x.set {
			m.fail(at, "sets cannot be encoded as JSON")
		}
		out := make(map[string]any, len(x.keys))
		for _, k := range x.keys {
			key, ok := k.(string)
			if !ok {
				m.fail(at, "JSON dictionary keys must be strings")
			}
			*budget -= len(key)
			out[key] = m.jsonValue(at, x.items[k], depth+1, budget)
		}
		return out
	default:
		m.fail(at, "cannot encode %s as JSON", typeName(v))
	}
	return nil
}
