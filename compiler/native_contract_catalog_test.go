package compiler

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"reflect"
	"testing"
	"testing/fstest"
)

// The declarative source is test input only, never linked into a release.
//
//go:embed native_docs.json
var nativeContractSource []byte

func TestNativeDescriptorCatalogParity(t *testing.T) {
	var source struct {
		Packages []struct {
			Path    string
			Exports []struct {
				Name           string
				BuildCondition string `json:"build_condition"`
				Contract       map[string]any
			}
		}
	}
	if err := json.Unmarshal(nativeContractSource, &source); err != nil {
		t.Fatal(err)
	}
	for _, pkg := range source.Packages {
		for _, e := range pkg.Exports {
			if e.Contract == nil {
				continue
			}
			installed := true
			switch e.BuildCondition {
			case "nutria_experimental_jsonpath":
				installed = jpDocs != ""
			case "nutria_experimental_typed_json":
				installed = typedJSONEnabled
			case "!nutria_experimental_typed_loop || nutria_experimental_parallel":
				installed = parallelExperimentEnabled
			case "":
			default:
				t.Fatalf("unknown profile %s", e.BuildCondition)
			}
			name := pkg.Path + "." + e.Name
			doc, err := Document(name)
			if !installed {
				if err == nil {
					t.Fatalf("%s exposed in wrong build", name)
				}
				continue
			}
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			got := doc.Packages[0].Exports[0].Contract
			var actual map[string]any
			if err := json.Unmarshal(got, &actual); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			want := e.Contract
			avail := want["availability"].(map[string]any)
			avail["installed"] = true
			if e.BuildCondition != "" {
				avail["build_condition"] = e.BuildCondition
			}
			if !reflect.DeepEqual(actual, want) {
				t.Fatalf("%s: got %#v, want %#v", name, actual, want)
			}
			original := append([]byte(nil), got...)
			got[0] = 'x'
			again, err := Document(name)
			if err != nil || !bytes.Equal(again.Packages[0].Exports[0].Contract, original) {
				t.Fatalf("%s: shared contract bytes", name)
			}
		}
	}
}
func TestNativeDescriptorRelationshipWitnesses(t *testing.T) {
	var out bytes.Buffer
	src := `pkg main
import enc/json
import core/result
fun Main() {
    let r = result.Success([7, "a"])
    Println(result.Value(r))
    let failure = result.Failure("agent_rejected", "no")
    Println(result.Code(failure), result.Error(failure))
    for path := ["good.json", "absent.json", "bad.json"] {
        match json.TryLoad(path) {
            ok(v) { Println(json.Dumps(v)) }
            err(code, _) { Println(code) }
        }
    }
}`
	files := fstest.MapFS{"good.json": {Data: []byte(`{"x":[null,true,7]}`)}, "bad.json": {Data: []byte(`["\ud800"]`)}}
	if err := RunEmbedded(context.Background(), EmbeddedOptions{Source: src, Stdout: &out, ReadFS: files}); err != nil ||
		out.String() != "[7, a]\nagent_rejected no\n{\"x\":[null,true,7]}\nnot_found\ninvalid_json\n" {
		t.Fatalf("%q %v", out.String(), err)
	}
	if parallelExperimentEnabled {
		out.Reset()
		src = `pkg main
import collections/list
fun Main() {
    let xs = [1, "a", 2]
    Println(list.Filter(xs, fun(x) { return x != 2 }))
    Println(list.Map(xs, fun(x) { return x == "a" }))
}`
		if err := RunEmbedded(context.Background(), EmbeddedOptions{Source: src, Stdout: &out}); err != nil || out.String() != "[1, a]\n[false, true, false]\n" {
			t.Fatalf("%q %v", out.String(), err)
		}
	}
}

func TestNativeDescriptorTypedJSONWitness(t *testing.T) {
	if !typedJSONEnabled {
		t.Skip("experimental profile disabled")
	}
	src := `pkg main
import enc/json
import core/result
fun Main() {
    let r = json.TryDecode(json.Parse("[1,2]"), List[Int])
    Println(result.Value(r))
    Println(json.Encode(result.Value(r), List[Int]))
    let bad = json.TryDecode(json.Parse("[1, false]"), List[Int])
    Println(result.Code(bad))
    let d = result.Details(bad)
    Println(d["errors"][0]["path"], d["truncated"])
    Println(json.Schema(List[Int])["type"])
}`
	var out bytes.Buffer
	if err := RunEmbedded(context.Background(), EmbeddedOptions{Source: src, Stdout: &out}); err != nil ||
		out.String() != "[1, 2]\n[1,2]\ninvalid_shape\n/1 false\narray\n" {
		t.Fatalf("%q %v", out.String(), err)
	}
}
