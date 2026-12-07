package compiler

import (
	"fmt"
	"math"

	"github.com/nutria-lang/nutriac/token"
)

// +2^63 is outside Int's range, but -2^63 is representable by both types.
const intLimit = 0x1p63

func mathModule() *module {
	return &module{name: "math", native: map[string]builtin{
		"ToFloat":       toFloat,
		"ToInt":         toInt,
		"FloorToInt":    roundingBuiltin("FloorToInt", math.Floor, false),
		"CeilToInt":     roundingBuiltin("CeilToInt", math.Ceil, false),
		"TruncToInt":    roundingBuiltin("TruncToInt", math.Trunc, false),
		"TryFloorToInt": roundingBuiltin("TryFloorToInt", math.Floor, true),
		"TryCeilToInt":  roundingBuiltin("TryCeilToInt", math.Ceil, true),
		"TryTruncToInt": roundingBuiltin("TryTruncToInt", math.Trunc, true),
	}}
}

func toFloat(_ *machine, at token.Pos, args []any) any {
	if len(args) != 1 {
		failNumericConversion(at, "math.ToFloat expects one Int argument")
	}
	n, ok := args[0].(int64)
	if !ok {
		failNumericConversion(at, "math.ToFloat expects Int, got %s", typeName(args[0]))
	}
	f := float64(n)
	// MaxInt64 rounds to +2^63. Check before converting back to avoid
	// implementation-dependent overflow in the host conversion.
	if f >= intLimit || int64(f) != n {
		failNumericConversion(at, "math.ToFloat: %d cannot be represented exactly as Float", n)
	}
	return f
}

func toInt(_ *machine, at token.Pos, args []any) any {
	if len(args) != 1 {
		failNumericConversion(at, "math.ToInt expects one Float argument")
	}
	f, ok := args[0].(float64)
	if !ok {
		failNumericConversion(at, "math.ToInt expects Float, got %s", typeName(args[0]))
	}
	if !(f >= -intLimit && f < intLimit) {
		failNumericConversion(at, "math.ToInt: %g is outside the Int range", f)
	}
	if math.Trunc(f) != f {
		failNumericConversion(at, "math.ToInt: %g is not a whole number", f)
	}
	return int64(f)
}

// Both modes share the same rounding and range checks. Only the expected
// range failure is converted into a Result; argument diagnostics stay fatal.
func roundingBuiltin(name string, round func(float64) float64, recoverRange bool) builtin {
	operation := "math." + name
	return func(_ *machine, at token.Pos, args []any) any {
		if len(args) != 1 {
			failNumericConversion(at, "%s expects one Int or Float argument", operation)
		}
		var n int64
		switch v := args[0].(type) {
		case int64:
			n = v // Don't route large integers through binary64.
		case float64:
			if math.IsNaN(v) || math.IsInf(v, 0) {
				failNumericConversion(at, "%s expects a finite Float", operation)
			}
			rounded := round(v)
			if rounded < -intLimit || rounded >= intLimit {
				message := fmt.Sprintf("%s: rounding %g produces a value outside the Int range", operation, v)
				if recoverRange {
					return inputResult{failure: &inputFailure{code: "out_of_range", message: message}}
				}
				failNumericConversion(at, "%s", message)
			}
			n = int64(rounded)
		default:
			failNumericConversion(at, "%s expects Int or Float, got %s", operation, typeName(args[0]))
		}
		if recoverRange {
			return inputResult{value: n}
		}
		return n
	}
}

func failNumericConversion(at token.Pos, format string, args ...any) {
	panic(&token.Diagnostic{At: at, Code: token.NumericConversion, Message: fmt.Sprintf(format, args...)})
}
