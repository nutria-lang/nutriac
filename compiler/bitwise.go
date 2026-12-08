package compiler

import (
	"fmt"

	"github.com/nutria-lang/nutriac/token"
)

func (m *machine) bitwiseError(at token.Pos, op, format string, args ...any) {
	panic(&token.Diagnostic{At: at, Range: token.WordSpan(at, op), Code: token.InvalidBitwise,
		Message: op + ": " + fmt.Sprintf(format, args...)})
}

func (m *machine) bitwise(at token.Pos, op string, left, right any) int64 {
	x, xOK := left.(int64)
	y, yOK := right.(int64)
	if !xOK || !yOK {
		m.bitwiseError(at, op, "expected two Int operands, got %s and %s", typeName(left), typeName(right))
	}
	switch op {
	case "&":
		return x & y
	case "^":
		return x ^ y
	case "|":
		return x | y
	case "<<", ">>":
		if y < 0 || y >= 64 {
			m.bitwiseError(at, op, "shift count must be between 0 and 63; got %d", y)
		}
		count := uint(y)
		if op == ">>" {
			return x >> count
		}
		shifted := x << count
		// A reversible signed shift has discarded no information and
		// has not changed the sign. This also handles shifting by 63.
		if shifted>>count != x {
			m.bitwiseError(at, op, "integer overflow")
		}
		return shifted
	}
	panic("unexpected bitwise operator")
}
