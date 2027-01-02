//go:build nutria_experimental_typed_json && nutria_experimental_record_invariants

package compiler

import (
	"math"

	"github.com/nutria-lang/nutriac/token"
)

// Project each whole clause independently. Fragments are valid draft 2020-12
// constraints on a value already satisfying its structural Nutria schema.
// Never export part of OR, NOT or any other unsupported clause.
func (c *contractSchemaState) projectRecord(m *machine, at token.Pos, r *recordType, schema *ordered) {
	if len(r.invariants) != len(r.invariantDecls) {
		panic(&token.Diagnostic{At: at, Code: token.InvalidRecordInvariant, Message: "record invariants were not fully linked"})
	}
	var all []any
	for i, clause := range r.invariants {
		if len(c.invariants) >= maxContractInvariantMetadata {
			panic(&token.Diagnostic{At: at, Code: token.JSONDocumentLimit, Message: "JSON contract invariant metadata exceeds limit"})
		}
		fragment := c.invariantSchema(m, at, clause.predicate)
		if fragment != nil && !c.mergeInvariantProperty(m, at, schema, fragment) {
			// The envelope contributes one level and the outer allOf
			// contributes a dictionary key and array index.
			if c.fitsJSONDepth(m, at, fragment, len(c.path)+3, true) {
				all = append(all, fragment)
			} else {
				fragment = nil // export no portion of an over-deep clause
			}
		}
		info := (recordInvariantFailure{record: r.updateLabel(), name: clause.name, predicate: r.invariantDecls[i].Predicate}).info(m, at, false)
		c.addInvariant(m, at, info, fragment != nil)
	}
	if len(all) > 0 {
		schema.put("allOf", &list{boxed: all})
	}
}

func invariantSchemaObject(key string, value any) *ordered {
	out := newOrderedSized(false, 1)
	out.put(key, value)
	return out
}

func (c *contractSchemaState) invariantSchemaPath(m *machine, at token.Pos, path []invariantField, constraint *ordered) *ordered {
	for j := len(path) - 1; j >= 0; j-- {
		c.projectCharge(m, at, 2)
		field := path[j]
		constraint = invariantSchemaObject("properties", invariantSchemaObject(field.record.fields[field.slot].Name.Text, constraint))
	}
	return constraint
}

func (c *contractSchemaState) invariantSchema(m *machine, at token.Pos, e *invariantExpr) *ordered {
	c.projectCharge(m, at, 2)
	switch e.op {
	case "literal":
		if b, ok := e.literal.(bool); ok {
			if b {
				return newOrdered(false)
			}
			return invariantSchemaObject("not", newOrdered(false))
		}
		return nil
	case "field":
		if e.typ == invariantBool {
			return c.invariantSchemaPath(m, at, e.path, invariantSchemaObject("const", true))
		}
		return nil
	case "!":
		if inner := c.invariantSchema(m, at, e.left); inner != nil {
			return invariantSchemaObject("not", inner)
		}
		return nil
	case "&&", "||":
		var operands []any
		if !c.collectInvariantOperands(m, at, e.left, e.op, &operands) || !c.collectInvariantOperands(m, at, e.right, e.op, &operands) {
			return nil
		}
		key := "allOf"
		if e.op == "||" {
			key = "anyOf"
		}
		return invariantSchemaObject(key, &list{boxed: operands})
	default:
		field, literal, op := e.left, e.right, e.op
		if field.op == "literal" && literal.op == "field" {
			field, literal = literal, field
			switch op {
			case "<":
				op = ">"
			case "<=":
				op = ">="
			case ">":
				op = "<"
			case ">=":
				op = "<="
			}
		}
		if field.op != "field" || literal.op != "literal" {
			return nil
		}
		value := literal.literal
		if v, ok := value.(*enumValue); ok {
			value = v.name.Text
		}
		var constraint *ordered
		switch op {
		case "==":
			constraint = invariantSchemaObject("const", value)
		case "!=":
			if v, ok := value.(string); ok && v == "" && field.typ.scalar == "String" {
				constraint = invariantSchemaObject("minLength", int64(1))
			} else {
				constraint = invariantSchemaObject("not", invariantSchemaObject("const", value))
			}
		default:
			switch n := value.(type) {
			case int64:
				switch op {
				case ">":
					if n == math.MaxInt64 {
						constraint = invariantSchemaObject("not", newOrdered(false))
					} else {
						constraint = invariantSchemaObject("minimum", n+1)
					}
				case ">=":
					constraint = invariantSchemaObject("minimum", n)
				case "<":
					if n == math.MinInt64 {
						constraint = invariantSchemaObject("not", newOrdered(false))
					} else {
						constraint = invariantSchemaObject("maximum", n-1)
					}
				case "<=":
					constraint = invariantSchemaObject("maximum", n)
				}
			case float64:
				key := map[string]string{">": "exclusiveMinimum", ">=": "minimum", "<": "exclusiveMaximum", "<=": "maximum"}[op]
				if key != "" {
					constraint = invariantSchemaObject(key, n)
				}
			}
		}
		if constraint != nil {
			return c.invariantSchemaPath(m, at, field.path, constraint)
		}
		return nil
	}
}

// Homogeneous Boolean chains are associative over total immutable
// predicates. Flatten without reordering operands, charging every visited
// operator even when an unsupported child causes the whole clause to be omitted.
func (c *contractSchemaState) collectInvariantOperands(m *machine, at token.Pos, e *invariantExpr, op string, operands *[]any) bool {
	if e.op == op {
		c.projectCharge(m, at, 2)
		return c.collectInvariantOperands(m, at, e.left, op, operands) && c.collectInvariantOperands(m, at, e.right, op, operands)
	}
	fragment := c.invariantSchema(m, at, e)
	if fragment == nil {
		return false
	}
	*operands = append(*operands, fragment)
	return true
}

// Keep obvious scalar restrictions in their property schema (including the
// exact Int bounds). More complex fragments stay separate in allOf. Only
// mutate when the complete direct constraint can be merged safely.
func (c *contractSchemaState) mergeInvariantProperty(m *machine, at token.Pos, schema, fragment *ordered) bool {
	for len(fragment.keys) == 1 && fragment.keys[0] == "properties" {
		c.projectCharge(m, at, 1)
		fp, ok := fragment.items["properties"].(*ordered)
		if !ok || len(fp.keys) != 1 {
			return false
		}
		sp, ok := schema.items["properties"].(*ordered)
		if !ok {
			return false
		}
		schema, ok = sp.items[fp.keys[0]].(*ordered)
		if !ok {
			return false
		}
		fragment, ok = fp.items[fp.keys[0]].(*ordered)
		if !ok {
			return false
		}
	}
	if len(fragment.keys) != 1 {
		return false
	}
	key := fragment.keys[0]
	switch key {
	case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "minLength", "const":
	default:
		return false
	}
	value := fragment.items[key]
	if old, exists := schema.items[key]; exists {
		switch n := value.(type) {
		case int64:
			if prior, ok := old.(int64); ok && (key == "minimum" || key == "maximum" || key == "minLength") {
				if key == "maximum" {
					value = min(prior, n)
				} else {
					value = max(prior, n)
				}
			} else {
				return false
			}
		case float64:
			if prior, ok := old.(float64); ok && key != "const" {
				if key == "maximum" || key == "exclusiveMaximum" {
					value = math.Min(prior, n)
				} else {
					value = math.Max(prior, n)
				}
			} else {
				return false
			}
		default:
			return false
		}
	}
	schema.put(key, value)
	return true
}
