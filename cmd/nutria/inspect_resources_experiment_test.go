//go:build nutria_experimental_resources

package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/compiler"
)

func TestResourceInspectionCLI(t *testing.T) {
	path := writeFixture(t, `pkg main
fun Main(){let _ = [1,2];Println("do not execute")}
fun Unused(){let _ = {1,2,3}}`)
	var r []compiler.EffectReport
	for _, args := range [][]string{{"inspect", "--resources", "--format=json", path}, {"inspect", "--resources", "--entry-only", "--format=json", path}, {"inspect", "--format=json", path}} {
		var out, errOut bytes.Buffer
		if rc := runCLIWithInput(args, forbiddenInspectInput{}, &out, &errOut); rc != 0 || errOut.Len() != 0 {
			t.Fatal(rc, out.String(), errOut.String())
		}
		var got compiler.EffectReport
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err, out.String())
		}
		r = append(r, got)
	}
	if !reflect.DeepEqual(r[0].Entry, r[1].Entry) || !r[1].EntryOnly || len(r[1].Functions) != 0 || r[2].Entry.Resources != nil || r[0].Entry.Resources.ListElements.Upper == nil || *r[0].Entry.Resources.ListElements.Upper != 2 {
		t.Fatal(r)
	}
	var out, errOut bytes.Buffer
	if rc := runCLI([]string{"inspect", "--resources", path}, &out, &errOut); rc != 0 || !strings.Contains(out.String(), "List elements") {
		t.Fatal(rc, out.String(), errOut.String())
	}
	if rc := runCLI([]string{"doc", "--resources"}, &out, &errOut); rc != 2 {
		t.Fatal(rc)
	}
}
