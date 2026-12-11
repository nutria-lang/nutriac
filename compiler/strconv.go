package compiler

import (
	"math"
	"strconv"

	"github.com/nutria-lang/nutriac/token"
)

func strconvModule() *module {
	return &module{name: "strconv", native: map[string]builtin{
		"FormatInt":     formatInt,
		"ParseInt":      parseIntBuiltin("ParseInt", false),
		"TryParseInt":   parseIntBuiltin("TryParseInt", true),
		"ParseFloat":    parseFloatBuiltin("ParseFloat", false),
		"TryParseFloat": parseFloatBuiltin("TryParseFloat", true),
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

func parseFloatBuiltin(name string, recoverInput bool) builtin {
	operation := "strconv." + name
	return func(m *machine, at token.Pos, args []any) any {
		if len(args) != 1 {
			failNumericConversion(at, "%s expects one String argument", operation)
		}
		s, ok := args[0].(string)
		if !ok {
			failNumericConversion(at, "%s expects String, got %s", operation, typeName(args[0]))
		}
		if len(s) > sourceLimit {
			failNumericConversion(at, "%s: input exceeds 1 MiB", operation)
		}

		// Charge before inspecting the input; validation and conversion both
		// run in native code and can scan long sequences of decimal digits.
		const bytesPerStep = 32
		if len(s) > 0 {
			m.charge(at, 1+(len(s)-1)/bytesPerStep)
		}
		n, code, reason := parseDecimalFloat(s)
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

func parseDecimalFloat(s string) (float64, string, string) {
	const invalid = "expected signed decimal digits with an optional fraction and exponent"
	pos := skipDecimalSign(s, 0)
	end := skipDecimalDigits(s, pos)
	if end == pos {
		return 0, "invalid_float", invalid
	}
	pos = end
	if pos < len(s) && s[pos] == '.' {
		pos++
		end = skipDecimalDigits(s, pos)
		if end == pos {
			return 0, "invalid_float", invalid
		}
		pos = end
	}
	if pos < len(s) && (s[pos] == 'e' || s[pos] == 'E') {
		pos = skipDecimalSign(s, pos+1)
		end = skipDecimalDigits(s, pos)
		if end == pos {
			return 0, "invalid_float", invalid
		}
		pos = end
	}
	if pos != len(s) {
		return 0, "invalid_float", invalid
	}

	// The lexical check excludes Go-specific spellings. Go supplies the
	// same binary64 rounding as Nutria literals, including signed zero.
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(n, 0) {
		return 0, "out_of_range", "decimal value is outside the finite Float range"
	}
	return n, "", ""
}

func skipDecimalSign(s string, i int) int {
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		return i + 1
	}
	return i
}

func skipDecimalDigits(s string, i int) int {
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}
