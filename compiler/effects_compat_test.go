//go:build nutria_test_effectsummary_compat && !nutria_experimental_resources

package compiler_test

import (
	"testing"

	"github.com/nutria-lang/nutriac/compiler"
)

// Compile an actual downstream unkeyed literal from the old public API.
// This deliberately tests source compatibility (run with -vet=off).
func TestResourceInspectionEffectSummaryCompatibility(t *testing.T) {
	s := compiler.EffectSummary{"main", "Main", "main.nutria", 1, nil, false, false, true, nil}
	if s.Name != "Main" || !s.Pure {
		t.Fatal(s)
	}
}
