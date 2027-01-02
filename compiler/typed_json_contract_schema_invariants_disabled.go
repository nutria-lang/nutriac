//go:build nutria_experimental_typed_json && !nutria_experimental_record_invariants

package compiler

import "github.com/nutria-lang/nutriac/token"

func (*contractSchemaState) projectRecord(*machine, token.Pos, *recordType, *ordered) {}
