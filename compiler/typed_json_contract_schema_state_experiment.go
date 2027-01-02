//go:build nutria_experimental_typed_json

package compiler

import "github.com/nutria-lang/nutriac/token"

type contractSchemaState struct {
	profile        string
	path           []documentPathPart
	invariants     []any
	metadataBytes  int
	projectionWork int
}

const maxContractInvariantMetadata = 256
const maxContractProjectionWork = 8192

func (c *contractSchemaState) projectCharge(m *machine, at token.Pos, n int) {
	if n > maxContractProjectionWork-c.projectionWork {
		panic(&token.Diagnostic{At: at, Code: token.JSONDocumentLimit, Message: "JSON contract invariant projection exceeds limit"})
	}
	m.charge(at, n)
	c.projectionWork += n
}

func (c *contractSchemaState) child(parts ...string) func() {
	before := len(c.path)
	for _, p := range parts {
		c.path = append(c.path, documentPathPart{key: p})
	}
	return func() { c.path = c.path[:before] }
}

func (c *contractSchemaState) addInvariant(m *machine, at token.Pos, info *recordInvariantInfo, represented bool) {
	path, truncated := boundedJSONPointer(c.path)
	if len(c.invariants) >= maxContractInvariantMetadata || truncated ||
		info.bytes()+len(path) > sourceLimit-c.metadataBytes {
		panic(&token.Diagnostic{At: at, Code: token.JSONDocumentLimit, Message: "JSON contract invariant metadata exceeds limit"})
	}
	if c.profile == "exact_invariants" && !represented {
		panic(&token.Diagnostic{At: at, Code: token.InvalidJSONTarget, Message: "exact_invariants cannot represent " + info.record + "." + info.name})
	}
	c.metadataBytes += info.bytes() + len(path)
	m.charge(at, 8+(len(path)+info.bytes()+15)/16)
	item := newOrderedSized(false, 7)
	item.put("record", info.record)
	item.put("name", info.name)
	item.put("expression", info.expression)
	item.put("expressionTruncated", info.truncated)
	item.put("jsonSchemaRepresentable", represented)
	item.put("schemaPath", path)
	c.invariants = append(c.invariants, item)
}

// Check actual emitted value depth, including array and property wrappers.
// Projection visits use the existing bounded projection meter; the final
// envelope check uses ordinary step accounting.
func (c *contractSchemaState) fitsJSONDepth(m *machine, at token.Pos, v any, depth int, projection bool) bool {
	if depth > jsonOutputMaxDepth {
		return false
	}
	if projection {
		c.projectCharge(m, at, 1)
	} else {
		m.step(at)
	}
	switch x := v.(type) {
	case *ordered:
		for _, k := range x.keys {
			if !c.fitsJSONDepth(m, at, x.items[k], depth+1, projection) {
				return false
			}
		}
	case *list:
		for i := 0; i < x.length(); i++ {
			if !c.fitsJSONDepth(m, at, x.item(i), depth+1, projection) {
				return false
			}
		}
	}
	return true
}
