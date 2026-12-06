package compiler

import "github.com/nutria-lang/nutriac/token"

type parameterContract struct {
	slot int
	kind string
}

func knownContract(kind string) bool {
	switch kind {
	case "Int", "Float", "Bool", "String", "List", "Dict", "Set":
		return true
	default:
		return false
	}
}

func contractKind(value any) string {
	switch v := value.(type) {
	case int64:
		return "Int"
	case float64:
		return "Float"
	case bool:
		return "Bool"
	case string:
		return "String"
	case *list:
		return "List"
	case *ordered:
		if v.set {
			return "Set"
		}
		return "Dict"
	default:
		return ""
	}
}

func (m *machine) checkContracts(fn *function, at token.Pos, args []any) {
	for _, c := range fn.contracts {
		value := args[c.slot]
		got := contractKind(value)
		if got == c.kind {
			continue
		}
		if got == "" {
			got = typeName(value)
		}
		m.fail(at, "%s: parameter %s expects %s, got %s", fn.decl.Name.Text, fn.decl.Params[c.slot].Text, c.kind, got)
	}
}
