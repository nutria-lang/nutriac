package main

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Intern independent JSON facets at generator time. The reference is a profile
// byte followed by four decimal byte offsets. Only a selected doc query expands
// its facets; evaluator, checker, and editor do not decode the pool.
type contractPool struct {
	prefix  string
	data    strings.Builder
	offsets map[string]int
}

func (p *contractPool) encode(c *contract) string {
	if p.offsets == nil {
		p.offsets = make(map[string]int)
	}
	var ref strings.Builder
	ref.WriteString(p.prefix)
	for i, field := range []struct {
		key   string
		value any
	}{
		{"returns", c.Returns}, {"failures", c.Failures}, {"capabilities", c.Capabilities}, {"availability", c.Availability},
	} {
		b, err := json.Marshal(field.value)
		if err != nil {
			fail("encode contract: %v", err)
		}
		fragment := strconv.Quote(field.key) + ":" + string(b)
		offset, ok := p.offsets[fragment]
		if !ok {
			offset = p.data.Len()
			p.offsets[fragment] = offset
			p.data.WriteString(fragment)
			p.data.WriteByte('\n')
		}
		if i != 0 {
			ref.WriteByte(',')
		}
		ref.WriteString(strconv.Itoa(offset))
	}
	return ref.String()
}
