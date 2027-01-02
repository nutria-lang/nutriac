//go:build nutria_experimental_resources

package main

import (
	"bytes"
	"encoding/json"
	"errors"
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

type selectiveInspectWriter struct {
	failOn       string
	short        bool
	failed       bool
	afterFailure int
}

func (w *selectiveInspectWriter) Write(p []byte) (int, error) {
	if w.failed {
		w.afterFailure++
		return len(p), nil
	}
	if strings.Contains(string(p), w.failOn) {
		w.failed = true
		if w.short {
			return len(p) - 1, nil
		}
		return 0, errors.New("injected failure")
	}
	return len(p), nil
}
func TestResourceInspectionTextWriterFailure(t *testing.T) {
	path := writeFixture(t, "pkg main\nfun Main(){Println(1)}\nfun Other(){}")
	for _, label := range []string{"Entry point", "List elements", "core.Println", "Functions and methods"} {
		for _, short := range []bool{false, true} {
			out := &selectiveInspectWriter{failOn: label, short: short}
			var stderr bytes.Buffer
			rc := runCLI([]string{"inspect", "--resources", path}, out, &stderr)
			if !out.failed || out.afterFailure != 0 || rc != 1 || stderr.String() != "unable to write effect report\n" {
				t.Fatalf("%q short=%v code=%d writer=%+v stderr=%q", label, short, rc, out, stderr.String())
			}
		}
	}
}
