//go:build !nutria_experimental_record_invariants

package ast

// Empty in ordinary builds; placed before the existing record fields.
type RecordInvariantState struct{}
