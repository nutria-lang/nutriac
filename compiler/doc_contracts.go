package compiler

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Expand only the selected descriptor, returning independently owned JSON.
// Each pool belongs to the same build profile as its documentation rows.
func expandNativeContract(ref string) json.RawMessage {
	if ref == "" {
		return nil
	}
	var pool string
	switch ref[0] {
	case 's':
		pool = standardDocsContracts
	case 'p':
		pool = jpDocsContracts
	case 'j':
		pool = typedJSONDocsContracts
	case 'r':
		pool = typedResultDocsContracts
	default:
		return nil
	}
	ref = ref[1:]
	var fields [4]string
	size := 5
	for i := range fields {
		part, rest, more := strings.Cut(ref, ",")
		if more != (i < len(fields)-1) {
			return nil
		}
		offset, err := strconv.Atoi(part)
		if err != nil || offset < 0 || offset >= len(pool) || (offset > 0 && pool[offset-1] != '\n') {
			return nil
		}
		fields[i], _, _ = strings.Cut(pool[offset:], "\n")
		size += len(fields[i])
		ref = rest
	}
	out := make(json.RawMessage, 0, size)
	out = append(out, '{')
	for i, field := range fields {
		if i != 0 {
			out = append(out, ',')
		}
		out = append(out, field...)
	}
	return append(out, '}')
}
