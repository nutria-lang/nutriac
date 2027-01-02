//go:build nutria_experimental_typed_json && nutria_experimental_record_invariants

package compiler

import "github.com/nutria-lang/nutriac/ast"

// Only Decode can introduce an invalid record from untrusted JSON. Encode's
// defensive recheck cannot introduce a new mutable dependency in a valid
// Nutria value, and TryDecode reports invariant failures as invalid_shape.
func typedJSONInvariantDecode(fn *function, e *ast.Expr, native string) bool {
	if native != "json.Decode" || len(e.Args) != 3 {
		return false
	}
	target := e.Args[2]
	shape, ok := target.StringValue.(*typedJSONShape)
	if !ok {
		text := target.Text
		if target.Kind == "member" && len(target.Args) == 1 && target.Args[0].Kind == "identifier" {
			text = target.Args[0].Text + "." + target.Text
		}
		var err error
		shape, err = shapeFromText(fn.pkg, fn.imports, text)
		if err != nil {
			return false
		}
	}
	seen := map[*recordType]bool{}
	pending := []*typedJSONShape{shape}
	for work := 0; len(pending) > 0; work++ {
		if work >= maxTypedJSONSchemaNodes {
			return true
		}
		i := len(pending) - 1
		s := pending[i]
		pending = pending[:i]
		if s == nil {
			continue
		}
		if r := s.record; r != nil && !seen[r] {
			if r.hasInvariants() {
				return true
			}
			seen[r] = true
			for slot := len(r.fields) - 1; slot >= 0; slot-- {
				pending = append(pending, typedJSONFieldShape(r, slot))
			}
		} else if s.elem != nil {
			pending = append(pending, s.elem)
		}
	}
	return false
}
