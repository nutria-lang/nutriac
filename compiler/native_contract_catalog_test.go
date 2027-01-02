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
				t.Fatalf("missing contract: %s.%s", pkg.Path, e.Name)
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
			if recordInvariantsEnabled && typedJSONEnabled && pkg.Path == "enc/json" && (e.Name == "Decode" || e.Name == "Encode") {
				f := want["failures"].(map[string]any)
				f["fatal_codes"] = append(f["fatal_codes"].([]any), "N3045")
				f["fatal_categories"] = append(f["fatal_categories"].([]any), "contract")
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
    Println(json.Contract(List[Int])["schema"]["type"])
}`
	var out bytes.Buffer
	if err := RunEmbedded(context.Background(), EmbeddedOptions{Source: src, Stdout: &out}); err != nil ||
		out.String() != "[1, 2]\n[1,2]\ninvalid_shape\n/1 false\narray\n" {
		t.Fatalf("%q %v", out.String(), err)
	}
}

func descriptorContract(t *testing.T, name string) map[string]any {
	t.Helper()
	d, err := Document(name)
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(d.Packages[0].Exports[0].Contract, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// These assertions are independent of the source catalog parity test: they
// lock the contract to observed runtime behavior, including forwarded data.
func TestNativeDescriptorForwardedResult(t *testing.T) {
	c := descriptorContract(t, "result.Value")
	f := c["failures"].(map[string]any)
	if f["recoverable_complete"] != false || len(f["recoverable_codes"].([]any)) != 0 {
		t.Fatalf("forwarded Result can carry arbitrary codes: %v", f)
	}
	var out bytes.Buffer
	src := `pkg main
import core/result
fun Main() {
    let nested = result.Success(result.Failure("forwarded_code", "inner error"))
    let inner = result.Value(nested)
    Println(result.Code(inner), result.Error(inner))
}`
	if err := RunEmbedded(context.Background(), EmbeddedOptions{Source: src, Stdout: &out}); err != nil || out.String() != "forwarded_code inner error\n" {
		t.Fatalf("%q %v", out.String(), err)
	}
}

func TestNativeDescriptorStdinRegistration(t *testing.T) {
	c := descriptorContract(t, "json.TryStdinItems")
	f := c["failures"].(map[string]any)
	if f["recoverable_complete"] != true || !reflect.DeepEqual(f["recoverable_codes"], []any{"invalid_json", "invalid_json_shape", "invalid_utf8", "io_error"}) {
		t.Fatalf("incorrect stream failure codes: %v", f)
	}
	a := c["availability"].(map[string]any)
	if a["installed"] != true || !reflect.DeepEqual(a["platforms"], []any{"native", "js/wasm", "wasip1/wasm"}) ||
		!reflect.DeepEqual(a["runtime_requirements"], map[string]any{"native": "run_with_stdin", "playground": "unavailable", "wasi": "unavailable"}) {
		t.Fatalf("incorrect registration or execution availability: %v", a)
	}
}

func TestNativeDescriptorJSONPathValue(t *testing.T) {
	if jpDocs == "" {
		t.Skip("experimental profile disabled")
	}
	query := descriptorContract(t, "json.Query")["returns"].([]any)[0].(map[string]any)
	tryQuery := descriptorContract(t, "json.TryQuery")["returns"].([]any)[0].(map[string]any)["success"].(map[string]any)
	if query["kind"] != "List" || tryQuery["kind"] != "List" ||
		!reflect.DeepEqual(query["element"], map[string]any{"kind": "json_value"}) ||
		!reflect.DeepEqual(tryQuery["element"], map[string]any{
			"kind": "unknown", "reason": "selected JSON-compatible value", "refined_kind": "json_value",
		}) {
		t.Fatalf("Query/TryQuery shapes or v1 compatibility differ: %v %v", query, tryQuery)
	}
	var out bytes.Buffer
	src := `pkg main
import enc/json
import core/result
fun Main() {
    let data = [1, null, {"name": "a"}]
    Println(json.Dumps(json.Query(data, "$[*]")))
    Println(json.Dumps(result.Value(json.TryQuery(data, "$[*]"))))
}`
	if err := RunEmbedded(context.Background(), EmbeddedOptions{Source: src, Stdout: &out}); err != nil || out.String() != "[1,null,{\"name\":\"a\"}]\n[1,null,{\"name\":\"a\"}]\n" {
		t.Fatalf("%q %v", out.String(), err)
	}
}

func TestNativeDescriptorInvariantConditionalMetadata(t *testing.T) {
	if !typedJSONEnabled {
		t.Skip("experimental typed JSON disabled")
	}
	for _, name := range []string{"json.Decode", "json.Encode"} {
		c := descriptorContract(t, name)
		f := c["failures"].(map[string]any)
		found := false
		for _, code := range f["fatal_codes"].([]any) {
			if code == "N3045" {
				found = true
			}
		}
		if found != recordInvariantsEnabled {
			t.Fatalf("%s: N3045 presence %t differs from invariant build %t", name, found, recordInvariantsEnabled)
		}
		conditional := f["conditional_fatal_codes"].([]any)
		if len(conditional) != 1 || conditional[0].(map[string]any)["code"] != "N3045" {
			t.Fatal(conditional)
		}
	}
	d := descriptorContract(t, "result.Details")
	fields := d["returns"].([]any)[0].(map[string]any)["options"].([]any)[1].(map[string]any)["fields"].([]any)
	errFields := fields[0].(map[string]any)["shape"].(map[string]any)["element"].(map[string]any)["fields"].([]any)
	last := errFields[len(errFields)-1].(map[string]any)
	if last["name"] != "invariant" || last["optional"] != true || last["build_condition"] != "nutria_experimental_record_invariants" {
		t.Fatal(last)
	}
	fields = last["shape"].(map[string]any)["fields"].([]any)
	if len(fields) != 5 || fields[4].(map[string]any)["name"] != "declared_at" {
		t.Fatal(fields)
	}
}
