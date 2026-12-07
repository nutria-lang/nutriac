package compiler

import (
	"strconv"

	"github.com/nutria-lang/nutriac/token"
)

func strconvModule() *module {
	return &module{name: "strconv", native: map[string]builtin{
		"FormatInt":   formatInt,
		"ParseInt":    parseIntBuiltin("ParseInt", false),
		"TryParseInt": parseIntBuiltin("TryParseInt", true),
	}}
}

func formatInt(_ *machine, at token.Pos, args []any) any {
	if len(args) != 1 {
		failNumericConversion(at, "strconv.FormatInt expects one Int argument")
	}
	n, ok := args[0].(int64)
	if !ok {
		failNumericConversion(at, "strconv.FormatInt expects Int, got %s", typeName(args[0]))
	}
	return strconv.FormatInt(n, 10)
}

func parseIntBuiltin(name string, recoverInput bool) builtin {
	operation := "strconv." + name
	return func(m *machine, at token.Pos, args []any) any {
		if len(args) != 1 {
			failNumericConversion(at, "%s expects one String argument", operation)
		}
		s, ok := args[0].(string)
		if !ok {
			failNumericConversion(at, "%s expects String, got %s", operation, typeName(args[0]))
		}

		// Account for native work even for long runs of leading zeros.
		const bytesPerStep = 32
		if len(s) > 0 {
			m.charge(at, 1+(len(s)-1)/bytesPerStep)
		}
		n, code, reason := parseDecimalInt(s)
		if code != "" {
			if recoverInput {
				return inputResult{failure: &inputFailure{code: code, message: operation + ": " + reason}}
			}
			failNumericConversion(at, "%s: %s", operation, reason)
		}
		if recoverInput {
			return inputResult{value: n}
		}
		return n
	}
}

func parseDecimalInt(s string) (int64, string, string) {
	const invalid = "expected an optional sign followed by ASCII decimal digits"
	start := 0
	if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
		start = 1
	}
	if start == len(s) {
		return 0, "invalid_integer", invalid
	}
	// Check the whole grammar first: an overflowing prefix with trailing
	// junk is malformed, not a well-formed integer outside the Int range.
	for i := start; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, "invalid_integer", invalid
		}
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		// After grammar validation, the only possible parser error is range.
		return 0, "out_of_range", "decimal integer is outside the Int range"
	}
	return n, "", ""
}
