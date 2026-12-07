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
		"ToFloat": toFloat,
		"ToInt":   toInt,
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

func failNumericConversion(at token.Pos, format string, args ...any) {
	panic(&token.Diagnostic{At: at, Code: token.NumericConversion, Message: fmt.Sprintf(format, args...)})
}
