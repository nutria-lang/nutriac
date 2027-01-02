//go:build !nutria_experimental_typed_json || !nutria_experimental_record_invariants

package compiler

import "encoding/json"

func installedInvariantDocContract(_, _ string, raw json.RawMessage) json.RawMessage { return raw }
