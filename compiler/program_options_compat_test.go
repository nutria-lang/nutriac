//go:build nutria_test_compileoptions_compat && nutria_experimental_prepared_program && !nutria_experimental_resources

package compiler_test

import (
	"context"
	"testing"

	"github.com/nutria-lang/nutriac"
	"github.com/nutria-lang/nutriac/compiler"
)

// Actual downstream source witnesses, intentionally unkeyed; vet is
// disabled for this isolated source compatibility fixture.
func TestResourceInspectionPreparedCompatibility(t *testing.T) {
	const source = "pkg main\nfun Main() {}"
	o := compiler.CompileOptions{source, nil, nil, nil}
	public := nutria.CompileOptions{source, nil, nil, nil}
	if _, err := compiler.CompileProgram(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	if _, err := nutria.Compile(context.Background(), public); err != nil {
		t.Fatal(err)
	}
}
