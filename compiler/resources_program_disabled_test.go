//go:build !nutria_experimental_resources && nutria_experimental_prepared_program

package compiler

import (
	"context"
	"strings"
	"testing"
)

func TestResourceInspectionPreparedDisabled(t *testing.T) {
	_, err := CompileProgram(context.Background(), CompileOptions{Source: "pkg main\nfun Main() {}", InspectResources: true})
	if err == nil || !strings.Contains(err.Error(), "resource inspection is not enabled") {
		t.Fatal(err)
	}
}
