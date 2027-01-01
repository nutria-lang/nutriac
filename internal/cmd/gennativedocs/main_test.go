package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Exercise the generator itself, including its error exit and the guarantee
// that malformed input produces neither a Go file nor a source catalog.
func TestGeneratorChild(t *testing.T) {
	switch os.Getenv("NUTRIA_GENERATOR_TEST_CHILD") {
	case "1":
		generate(false)
	case "check":
		generate(true)
	default:
		return
	}
	os.Exit(0)
}

type documentMap = map[string]any

func findExport(t *testing.T, doc documentMap, path, name string) documentMap {
	t.Helper()
	for _, raw := range doc["packages"].([]any) {
		p := raw.(map[string]any)
		if p["path"] != path {
			continue
		}
		for _, raw := range p["exports"].([]any) {
			e := raw.(map[string]any)
			if e["name"] == name {
				return e
			}
		}
	}
	t.Fatalf("missing %s.%s", path, name)
	return nil
}
func TestGeneratorRejectsMalformedSource(t *testing.T) {
	raw, err := os.ReadFile("../../../compiler/native_docs.json")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		mutate  func(documentMap)
		message string
	}{
		{"overload-specific-relationship", func(d documentMap) {
			e := findExport(t, d, "math", "Abs")
			e["arguments"].(documentMap)["alternatives"] = [][][]string{{{"List"}}, {{"Result"}}}
			e["contract"].(documentMap)["returns"] = []documentMap{
				{"kind": "unknown", "reason": "test list element", "relationship": documentMap{"kind": "argument_element", "argument_index": 0}},
				{"kind": "unknown", "reason": "test Result payload", "relationship": documentMap{"kind": "result_success", "argument_index": 0}},
			}
		}, ""},
		{"overload-relationship-wrong-alternative", func(d documentMap) {
			e := findExport(t, d, "math", "Abs")
			e["arguments"].(documentMap)["alternatives"] = [][][]string{{{"List"}}, {{"Result"}}}
			e["contract"].(documentMap)["returns"] = []documentMap{
				{"kind": "unknown", "reason": "test Result payload", "relationship": documentMap{"kind": "result_success", "argument_index": 0}},
				{"kind": "unknown", "reason": "test list element", "relationship": documentMap{"kind": "argument_element", "argument_index": 0}},
			}
		}, "invalid return shape"},
		{"missing-non-pilot-export", func(d documentMap) {
			for _, raw := range d["packages"].([]any) {
				p := raw.(documentMap)
				if p["path"] != "builtin" {
					continue
				}
				exports := p["exports"].([]any)
				for i, raw := range exports {
					if raw.(documentMap)["name"] == "Len" {
						p["exports"] = append(exports[:i], exports[i+1:]...)
						return
					}
				}
			}
			t.Fatal("missing fixture")
		}, "missing native export: builtin.Len"},
		{"missing-non-pilot-contract", func(d documentMap) {
			delete(findExport(t, d, "builtin", "Len"), "contract")
		}, "missing native contract: builtin.Len"},
		{"tuple-needs-two-items", func(d documentMap) {
			s := findExport(t, d, "datetime", "DurationParts")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)
			s["items"] = []documentMap{{"kind": "Int"}}
		}, "invalid return shape"},
		{"items-on-scalar", func(d documentMap) {
			s := findExport(t, d, "builtin", "Len")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)
			s["items"] = []documentMap{{"kind": "Int"}}
		}, "invalid return shape"},
		{"noncallable-return", func(d documentMap) {
			findExport(t, d, "datetime", "Timestamp")["contract"].(documentMap)["returns"] = []documentMap{{"kind": "Int"}}
		}, "invalid type contract"},
		{"missing-type-shape", func(d documentMap) {
			delete(findExport(t, d, "datetime", "Timestamp")["contract"].(documentMap), "type_shape")
		}, "invalid type contract"},
		{"plain-text-stream-cannot-emit-result", func(d documentMap) {
			f := findExport(t, d, "io/text", "Lines")["contract"].(documentMap)["failures"].(documentMap)
			f["recoverable_codes"] = []string{"io_error"}
		}, "recoverable codes require"},
		{"missing-pilot-contract", func(d documentMap) {
			delete(findExport(t, d, "enc/json", "Parse"), "contract")
		}, "missing native contract"},
		{"missing-pilot-export", func(d documentMap) {
			for _, raw := range d["packages"].([]any) {
				p := raw.(documentMap)
				if p["path"] == "collections/list" {
					exports := p["exports"].([]any)
					for i, raw := range exports {
						if raw.(documentMap)["name"] == "Map" {
							p["exports"] = append(exports[:i], exports[i+1:]...)
							return
						}
					}
				}
			}
			t.Fatal("missing fixture")
		}, "missing native export: collections/list.Map"},
		{"missing-pilot-package", func(d documentMap) {
			pkgs := d["packages"].([]any)
			for i, raw := range pkgs {
				if raw.(documentMap)["path"] == "core/result" {
					d["packages"] = append(pkgs[:i], pkgs[i+1:]...)
					return
				}
			}
			t.Fatal("missing fixture")
		}, "missing native export: core/result.Code"},
		{"unlisted-native-export", func(d documentMap) {
			for _, raw := range d["packages"].([]any) {
				p := raw.(documentMap)
				if p["path"] != "builtin" {
					continue
				}
				e := findExport(t, d, "builtin", "Len")
				copy := documentMap{}
				for k, v := range e {
					copy[k] = v
				}
				copy["name"], copy["declaration"] = "OtherLen", strings.Replace(e["declaration"].(string), "Len(", "OtherLen(", 1)
				p["exports"] = append(p["exports"].([]any), copy)
				return
			}
			t.Fatal("missing fixture")
		}, "unlisted native export: builtin.OtherLen"},
		{"new-json-export-without-contract", func(d documentMap) {
			for _, raw := range d["packages"].([]any) {
				p := raw.(documentMap)
				if p["path"] == "enc/json" {
					e := findExport(t, d, "enc/json", "Loads")
					e2 := documentMap{}
					for k, v := range e {
						e2[k] = v
					}
					e2["name"], e2["declaration"] = "NewLoads", "NewLoads(s: String)"
					delete(e2, "contract")
					p["exports"] = append(p["exports"].([]any), e2)
					return
				}
			}
			t.Fatal("missing fixture")
		}, "missing native contract: enc/json.NewLoads"},
		{"wrong-type-operand-index", func(d documentMap) {
			s := findExport(t, d, "enc/json", "Decode")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)
			s["relationship"].(documentMap)["argument_index"] = 0
		}, "invalid return shape: enc/json.Decode"},
		{"wrong-nested-type-operand-index", func(d documentMap) {
			s := findExport(t, d, "enc/json", "TryDecode")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["success"].(documentMap)
			s["relationship"].(documentMap)["argument_index"] = 0
		}, "invalid return shape: enc/json.TryDecode"},
		{"type-operand-on-ordinary-value", func(d documentMap) {
			s := findExport(t, d, "core/result", "Success")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["success"].(documentMap)
			s["relationship"].(documentMap)["kind"] = "type_operand"
		}, "invalid return shape: core/result.Success"},
		{"type-operand-without-build-condition", func(d documentMap) {
			delete(findExport(t, d, "enc/json", "Decode"), "build_condition")
		}, "invalid return shape: enc/json.Decode"},
		{"ordinary-argument-refers-to-type-operand", func(d documentMap) {
			s := findExport(t, d, "enc/json", "Decode")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)
			s["relationship"].(documentMap)["kind"] = "argument"
		}, "invalid return shape: enc/json.Decode"},
		{"nested-argument-refers-to-type-operand", func(d documentMap) {
			s := findExport(t, d, "enc/json", "TryDecode")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["success"].(documentMap)
			s["relationship"].(documentMap)["kind"] = "argument"
		}, "invalid return shape: enc/json.TryDecode"},
		{"static-code-opaque-return", func(d documentMap) {
			f := findExport(t, d, "enc/json", "CompilePath")["contract"].(documentMap)["failures"].(documentMap)
			f["recoverable_codes"] = []string{"invalid_jsonpath"}
		}, "recoverable codes require a Result or Result item stream: enc/json.CompilePath"},
		{"static-code-nested-result-data", func(d documentMap) {
			c := findExport(t, d, "enc/json", "Query")["contract"].(documentMap)
			c["returns"] = []documentMap{{"kind": "List", "element": documentMap{"kind": "Result", "success": documentMap{"kind": "String"}}}}
			c["failures"].(documentMap)["recoverable_codes"] = []string{"invalid_jsonpath"}
		}, "recoverable codes require a Result or Result item stream: enc/json.Query"},
		{"static-code-non-result-stream", func(d documentMap) {
			c := findExport(t, d, "enc/json", "TryStdinItems")["contract"].(documentMap)
			c["returns"] = []documentMap{{"kind": "JSON item stream", "element": documentMap{"kind": "String"}}}
		}, "recoverable codes require a Result or Result item stream: enc/json.TryStdinItems"},
		{"static-code-result-stream", func(d documentMap) {
			f := findExport(t, d, "enc/json", "TryStdinItems")["contract"].(documentMap)["failures"].(documentMap)
			f["recoverable_codes"] = []string{"invalid_json_shape"}
		}, ""},
		{"static-code-direct-result-union", func(d documentMap) {
			c := findExport(t, d, "enc/json", "CompilePath")["contract"].(documentMap)
			c["returns"] = []documentMap{{"kind": "union", "options": []documentMap{{"kind": "compiled JSONPath"}, {"kind": "Result", "success": documentMap{"kind": "never"}}}}}
			c["failures"].(documentMap)["recoverable_codes"] = []string{"invalid_jsonpath"}
		}, ""},
		{"unknown-refinement", func(d documentMap) {
			s := findExport(t, d, "enc/json", "TryQuery")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["success"].(documentMap)["element"].(documentMap)
			s["refined_kind"] = "NotAValueKind"
		}, "invalid return shape: enc/json.TryQuery"},
		{"refinement-on-known-shape", func(d documentMap) {
			s := findExport(t, d, "enc/json", "Query")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["element"].(documentMap)
			s["refined_kind"] = "json_value"
		}, "invalid return shape: enc/json.Query"},
		{"refinement-with-relationship", func(d documentMap) {
			s := findExport(t, d, "enc/json", "TryQuery")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["success"].(documentMap)["element"].(documentMap)
			s["relationship"] = documentMap{"kind": "argument", "argument_index": 0}
		}, "invalid return shape: enc/json.TryQuery"},
		{"dynamic-code-non-result", func(d documentMap) {
			f := findExport(t, d, "enc/json", "CompilePath")["contract"].(documentMap)["failures"].(documentMap)
			f["recoverable_code_argument_index"], f["recoverable_complete"] = 0, false
		}, "invalid dynamic recoverable code: enc/json.CompilePath"},
		{"relationship-out-of-range", func(d documentMap) {
			s := findExport(t, d, "collections/list", "Map")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["element"].(documentMap)
			s["relationship"].(documentMap)["argument_index"] = 2
		}, "invalid return shape"},
		{"relationship-wrong-kind", func(d documentMap) {
			s := findExport(t, d, "collections/list", "Map")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["element"].(documentMap)
			s["relationship"].(documentMap)["argument_index"] = 0
		}, "invalid return shape"},
		{"relationship-no-index", func(d documentMap) {
			s := findExport(t, d, "collections/list", "Map")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["element"].(documentMap)
			delete(s["relationship"].(documentMap), "argument_index")
		}, "invalid return shape"},
		{"relationship-unknown-kind", func(d documentMap) {
			s := findExport(t, d, "collections/list", "Map")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["element"].(documentMap)
			s["relationship"].(documentMap)["kind"] = "arbitrary_expression"
		}, "invalid return shape"},
		{"dynamic-code-invalid-index", func(d documentMap) {
			findExport(t, d, "core/result", "Failure")["contract"].(documentMap)["failures"].(documentMap)["recoverable_code_argument_index"] = 7
		}, "invalid dynamic recoverable code"},
		{"invalid-union", func(d documentMap) {
			findExport(t, d, "core/result", "Details")["contract"].(documentMap)["returns"].([]any)[0].(documentMap)["options"] = []documentMap{{"kind": "null"}}
		}, "invalid return shape"},
		{"invalid-platform", func(d documentMap) {
			findExport(t, d, "enc/json", "Loads")["contract"].(documentMap)["availability"].(documentMap)["platforms"] = []string{"unknown"}
		}, "invalid contract platform"},
		{"valid", func(documentMap) {}, ""},
		{"contradictory-parameter-kind", func(d documentMap) {
			findExport(t, d, "io/text", "TryLoad")["arguments"].(map[string]any)["alternatives"] = [][][]string{{{"Int"}}}
		}, "argument rule contradicts declared parameter kind String"},
		{"broader-parameter-kind", func(d documentMap) {
			findExport(t, d, "io/text", "TryLoad")["arguments"].(map[string]any)["alternatives"] = [][][]string{{{"String", "Int"}}}
		}, "argument rule contradicts declared parameter kind String"},
		{"unknown-typed-parameter", func(d documentMap) {
			findExport(t, d, "io/text", "TryLoad")["arguments"].(map[string]any)["alternatives"] = [][][]string{{nil}}
		}, "argument rule contradicts declared parameter kind String"},
		{"contradictory-return-kind", func(d documentMap) {
			findExport(t, d, "io/text", "Split")["contract"].(map[string]any)["returns"] = []documentMap{{"kind": "String"}}
		}, "return shape contradicts declared return kind List"},
		{"unknown-enriched-return-kind", func(d documentMap) {
			findExport(t, d, "io/text", "Split")["declaration"] = "Split(s: String, sep: String) Lsit"
		}, "unknown declared return kind"},
		{"unknown-unenriched-return-kind", func(d documentMap) {
			findExport(t, d, "math", "Abs")["declaration"] = "Abs(x) Lsit"
		}, "unknown declared return kind"},
		{"typed-variadic-wildcard-tail", func(d documentMap) {
			e := findExport(t, d, "builtin", "Print")
			e["declaration"] = "Print(values: String...)"
			e["arguments"].(map[string]any)["alternatives"] = [][][]string{{{"String"}, nil}}
		}, "argument rule contradicts declared parameter kind String"},
		{"typed-variadic-wrong-tail", func(d documentMap) {
			e := findExport(t, d, "builtin", "Print")
			e["declaration"] = "Print(values: String...)"
			e["arguments"].(map[string]any)["alternatives"] = [][][]string{{{"String"}, {"Int"}}}
		}, "argument rule contradicts declared parameter kind String"},
		{"typed-variadic-valid-tail", func(d documentMap) {
			e := findExport(t, d, "builtin", "Print")
			e["declaration"] = "Print(values: String...)"
			e["arguments"].(map[string]any)["alternatives"] = [][][]string{{{"String"}, {"String"}}}
		}, ""},
		{"typed-optional-wrong-default", func(d documentMap) {
			e := findExport(t, d, "io/text", "WordCounts")
			e["declaration"] = `WordCounts(lines, mode: Int = "oops") Dict`
			e["arguments"].(map[string]any)["alternatives"] = [][][]string{{{"text line stream"}, {"Int"}}}
		}, "quoted optional argument requires String"},
		{"typed-optional-valid-default", func(d documentMap) {
			findExport(t, d, "io/text", "WordCounts")["declaration"] = `WordCounts(lines, mode: String = "exact") Dict`
		}, ""},
		{"null-runtime-requirement", func(d documentMap) {
			findExport(t, d, "io/text", "TryLoad")["contract"].(map[string]any)["availability"].(map[string]any)["runtime_requirements"] = documentMap{"backend": nil}
		}, "invalid runtime requirement"},
		{"empty-runtime-requirement", func(d documentMap) {
			findExport(t, d, "io/text", "TryLoad")["contract"].(map[string]any)["availability"].(map[string]any)["runtime_requirements"] = documentMap{"backend": ""}
		}, "invalid runtime requirement"},
		{"valid-quoted-comma", func(d documentMap) {
			findExport(t, d, "io/text", "WordCounts")["declaration"] = `WordCounts(lines, mode = ", ") Dict`
		}, ""},
		{"valid-escaped-quote", func(d documentMap) {
			findExport(t, d, "io/text", "WordCounts")["declaration"] = `WordCounts(lines, mode = "a\", b") Dict`
		}, ""},
		{"missing-conditional", func(d documentMap) {
			delete(findExport(t, d, "io/text", "TryLoad")["contract"].(map[string]any)["capabilities"].(map[string]any)["requirements"].([]any)[0].(map[string]any), "conditional")
		}, "missing or null conditional"},
		{"null-conditional", func(d documentMap) {
			findExport(t, d, "io/text", "TryLoad")["contract"].(map[string]any)["capabilities"].(map[string]any)["requirements"].([]any)[0].(map[string]any)["conditional"] = nil
		}, "missing or null conditional"},
		{"valid-conditional-true", func(d documentMap) {
			findExport(t, d, "io/text", "TryLoad")["contract"].(map[string]any)["capabilities"].(map[string]any)["requirements"].([]any)[0].(map[string]any)["conditional"] = true
		}, ""},
		{"missing-completeness", func(d documentMap) {
			delete(findExport(t, d, "io/text", "TryLoad")["contract"].(map[string]any)["failures"].(map[string]any), "recoverable_complete")
		}, "incomplete contract"},
		{"null-capability-completeness", func(d documentMap) {
			findExport(t, d, "collections/list", "Map")["contract"].(map[string]any)["capabilities"].(map[string]any)["complete"] = nil
		}, "incomplete contract"},
		{"missing-min", func(d documentMap) { delete(findExport(t, d, "math", "Abs")["arguments"].(map[string]any), "min_args") }, "min_args and max_args must be present"},
		{"null-min", func(d documentMap) { findExport(t, d, "math", "Abs")["arguments"].(map[string]any)["min_args"] = nil }, "min_args and max_args must be present"},
		{"missing-max-zero", func(d documentMap) {
			delete(findExport(t, d, "os/cli", "Args")["arguments"].(map[string]any), "max_args")
		}, "min_args and max_args must be present"},
		{"null-max-zero", func(d documentMap) {
			findExport(t, d, "os/cli", "Args")["arguments"].(map[string]any)["max_args"] = nil
		}, "min_args and max_args must be present"},
		{"wrong-explicit-min", func(d documentMap) { findExport(t, d, "math", "Abs")["arguments"].(map[string]any)["min_args"] = 0 }, "argument rule arity differs"},
		{"package-summary-newline", func(d documentMap) { d["packages"].([]any)[0].(map[string]any)["summary"] = "good\nsecond line" }, "invalid package"},
		{"package-summary-raw-delimiter", func(d documentMap) { d["packages"].([]any)[0].(map[string]any)["summary"] = "bad ` text" }, "invalid package"},
		{"package-path-newline", func(d documentMap) { d["packages"].([]any)[0].(map[string]any)["path"] = "builtin\nother" }, "invalid package"},
		{"package-path-raw-delimiter", func(d documentMap) { d["packages"].([]any)[0].(map[string]any)["path"] = "builtin`" }, "invalid package"},
		{"unclosed", func(d documentMap) { findExport(t, d, "math", "Abs")["declaration"] = "Abs(" }, "malformed function signature"},
		{"extra-paren", func(d documentMap) { findExport(t, d, "math", "Abs")["declaration"] = "Abs(x))" }, "malformed parameter"},
		{"invalid-return", func(d documentMap) {
			findExport(t, d, "io/text", "Split")["declaration"] = "Split(s: String, sep: String) List junk"
		}, "malformed function signature"},
		{"optional-not-last", func(d documentMap) { findExport(t, d, "math", "Min")["declaration"] = "Min(a = \"x\", b)" }, "optional or variadic parameter must be last"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var d documentMap
			if err := json.Unmarshal(raw, &d); err != nil {
				t.Fatal(err)
			}
			tc.mutate(d)
			data, err := json.Marshal(d)
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			compilerDir := filepath.Join(root, "compiler")
			if err := os.Mkdir(compilerDir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(compilerDir, "native_docs.json"), data, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestGeneratorChild$")
			cmd.Dir = compilerDir
			cmd.Env = append(os.Environ(), "NUTRIA_GENERATOR_TEST_CHILD=1")
			out, err := cmd.CombinedOutput()
			outputs := []string{filepath.Join(compilerDir, "doc_native_generated.go"), filepath.Join(compilerDir, "doc_jsonpath_generated.go"), filepath.Join(compilerDir, "doc_typed_json_generated.go"), filepath.Join(compilerDir, "doc_typed_result_generated.go"), filepath.Join(root, "docs/generated/native-api-catalog.json")}
			if tc.message == "" {
				if err != nil {
					t.Fatalf("valid source: %v %s", err, out)
				}
				for _, p := range outputs {
					if _, err := os.Stat(p); err != nil {
						t.Fatal(err)
					}
				}
				return
			}
			if err == nil || !strings.Contains(string(out), tc.message) {
				t.Fatalf("expected %q: %v %s", tc.message, err, out)
			}
			for _, p := range outputs {
				if _, err := os.Stat(p); !os.IsNotExist(err) {
					t.Fatalf("invalid source emitted %s (%v)", p, err)
				}
			}
		})
	}
}
