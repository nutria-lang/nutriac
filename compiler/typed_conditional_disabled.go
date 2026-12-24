//go:build !nutria_experimental_conditional_transform

package compiler

import "github.com/nutria-lang/nutriac/token"

const typedConditionalTransformEnabled = false

// Compile-time eliminated by typedConditionalTransformEnabled in normal
// builds; the experimental plan and worker code are not compiled at all.
func (*machine) tryConditionalTransform(token.Pos, *list, *function, bool, bool) (*list, bool) {
	return nil, false
}
