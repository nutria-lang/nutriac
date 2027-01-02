//go:build nutria_experimental_prepared_program && nutria_experimental_resource_runtime

package compiler

import (
	"math"
	"unicode/utf8"

	"github.com/nutria-lang/nutriac/token"
)

// Validate the bounded typed response without allocating any guest slots.
// Host schemas are acyclic and both depth and work are bounded by the
// existing host conversion budget; a repeated reference is copied and
// therefore contributes once for every occurrence, not just once per object.
func resourceHostReplyShape(t *hostType, v any, b *hostBudget, depth int, slots *int) bool {
	if depth >= hostDepth || b.nodes <= 0 {
		return false
	}
	b.nodes--
	if t.listOf != nil {
		xs, ok := v.([]any)
		if !ok || len(xs) > b.nodes {
			return false
		}
		*slots += len(xs)
		for _, x := range xs {
			if !resourceHostReplyShape(t.listOf, x, b, depth+1, slots) {
				return false
			}
		}
		return true
	}
	if r := t.record; r != nil {
		if len(t.fields) > b.nodes || recordInvariantsEnabled && r.hasInvariants() {
			return false
		}
		rec, ok := v.(map[string]any)
		if !ok || len(rec) != len(t.fields) {
			return false
		}
		for i, f := range t.fields {
			x, exists := rec[r.fields[i].Name.Text]
			if !exists || !resourceHostReplyShape(f, x, b, depth+1, slots) {
				return false
			}
		}
		return true
	}
	switch t.name {
	case "Int":
		_, ok := v.(int64)
		return ok
	case "Float":
		x, ok := v.(float64)
		return ok && !math.IsNaN(x) && !math.IsInf(x, 0)
	case "Bool":
		_, ok := v.(bool)
		return ok
	case "String":
		x, ok := v.(string)
		if !ok || len(x) > b.bytes || !utf8.ValidString(x) {
			return false
		}
		b.bytes -= len(x)
		return true
	}
	return false
}

func (m *machine) resourceHostResponse(t *hostType, v any, before hostBudget, at token.Pos, key string) bool {
	if !m.resourceActive() {
		return false
	}
	budget := before
	slots := 0
	if !resourceHostReplyShape(t, v, &budget, 0, &slots) {
		m.fail(at, "%s: incompatible or oversized host result (expected %s)", key, t.name)
	}
	// Preserve successful-run billed conversion steps but admit them and
	// logical growth before allocating the detached guest value.
	m.charge(at, before.nodes-budget.nodes+(before.bytes-budget.bytes)/16)
	m.resourceGrowth(at, runtimeResourceList, slots)
	return true
}
