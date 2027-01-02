//go:build !nutria_experimental_resources && nutria_experimental_prepared_program

package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

func TestResourceInspectionPreparedDisabled(t *testing.T) {
	if typ := reflect.TypeOf(CompileOptions{}); typ.NumField() != 4 {
		t.Fatalf("prepared-only CompileOptions layout changed: %v", typ)
	} else if _, exists := typ.FieldByName("InspectResources"); exists {
		t.Fatal("disabled build exposes the resource option")
	}
	p, err := CompileProgram(context.Background(), CompileOptions{Source: "pkg main\nfun Main() {}"})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(p.Descriptor().Entrypoints[0].Effects)
	if err != nil || bytes.Contains(raw, []byte(`"resources"`)) {
		t.Fatal(string(raw), err)
	}
}
