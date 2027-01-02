package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func contractDigest(t *testing.T, value any) string {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b))
}

// Fingerprints are derived from the exact v0.59.0 declarative source,
// with canonical JSON object ordering. Existing fields and all 34 enriched
// contracts must remain byte-equivalent after canonicalization.
//
//go:embed testdata/native-contracts-v059.json
var nativeContractV059 []byte

func TestNativeDescriptorV059Compatibility(t *testing.T) {
	if err := checkNativeDescriptorV059Compatibility(t, nativeContractSource); err != nil {
		t.Fatal(err)
	}
}

func checkNativeDescriptorV059Compatibility(t *testing.T, raw []byte) error {
	t.Helper()
	var old struct {
		Legacy    map[string]string `json:"legacy_exports"`
		Contracts map[string]string `json:"contracts"`
	}
	if err := json.Unmarshal(nativeContractV059, &old); err != nil {
		return err
	}
	if len(old.Contracts) != 34 || len(old.Legacy) != 115 {
		return fmt.Errorf("invalid legacy fixture coverage: %d contracts, %d exports", len(old.Contracts), len(old.Legacy))
	}
	var source map[string]any
	if err := json.Unmarshal(raw, &source); err != nil {
		return err
	}
	seen := make(map[string]bool)
	for _, p := range source["packages"].([]any) {
		pkg := p.(map[string]any)
		for _, export := range pkg["exports"].([]any) {
			e := export.(map[string]any)
			key := pkg["path"].(string) + "." + e["name"].(string)
			if seen[key] {
				return fmt.Errorf("duplicate native export: %s", key)
			}
			seen[key] = true
			if expected, ok := old.Contracts[key]; ok {
				// Only the explicitly introduced conditional outcome and
				// optional repair field may extend these experimental v1
				// descriptors. Keep every preexisting fingerprint intact.
				contract := e["contract"].(map[string]any)
				switch key {
				case "enc/json.Decode", "enc/json.Encode":
					delete(contract["failures"].(map[string]any), "conditional_fatal_codes")
				case "core/result.Details":
					options := contract["returns"].([]any)[0].(map[string]any)["options"].([]any)
					fields := options[1].(map[string]any)["fields"].([]any)
					elem := fields[0].(map[string]any)["shape"].(map[string]any)["element"].(map[string]any)
					oldFields := elem["fields"].([]any)
					keep := make([]any, 0, len(oldFields))
					for _, field := range oldFields {
						if field.(map[string]any)["name"] != "invariant" {
							keep = append(keep, field)
						}
					}
					elem["fields"] = keep
				}
				if got := contractDigest(t, contract); got != expected {
					return fmt.Errorf("%s changed v0.59 contract: %s", key, got)
				}
			}
			delete(e, "contract")
			if expected, ok := old.Legacy[key]; ok {
				if got := contractDigest(t, e); got != expected {
					return fmt.Errorf("%s changed legacy export metadata: %s", key, got)
				}
			}
		}
	}
	// Approved removal of the experimental Schema shape only. The
	// replacement Contract must exist; stable fingerprints are unchanged.
	if !seen["enc/json.Contract"] || seen["enc/json.Schema"] {
		return fmt.Errorf("experimental Schema must be replaced by Contract")
	}
	for key := range old.Contracts {
		if key == "enc/json.Schema" {
			continue
		}
		if !seen[key] {
			return fmt.Errorf("missing v0.59 contract: %s", key)
		}
	}
	for key := range old.Legacy {
		if key == "enc/json.Schema" {
			continue
		}
		if !seen[key] {
			return fmt.Errorf("missing v0.59 export: %s", key)
		}
	}
	return nil
}

func TestNativeDescriptorV059CoverageRejectsMissingAndDuplicate(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		duplicate  bool
	}{
		{"missing", "missing v0.59 contract: core/result.Error", false},
		{"duplicate-masks-missing", "duplicate native export: core/result.Code", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var source map[string]any
			if err := json.Unmarshal(nativeContractSource, &source); err != nil {
				t.Fatal(err)
			}
			for _, raw := range source["packages"].([]any) {
				p := raw.(map[string]any)
				if p["path"] != "core/result" {
					continue
				}
				exports := p["exports"].([]any)
				var code any
				for _, row := range exports {
					if row.(map[string]any)["name"] == "Code" {
						code = row
					}
				}
				for i, row := range exports {
					if row.(map[string]any)["name"] != "Error" {
						continue
					}
					if tc.duplicate {
						exports[i] = code
					} else {
						p["exports"] = append(exports[:i], exports[i+1:]...)
					}
					break
				}
			}
			b, err := json.Marshal(source)
			if err != nil {
				t.Fatal(err)
			}
			if err := checkNativeDescriptorV059Compatibility(t, b); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
		})
	}
}

func TestNativeDescriptorRemainingShapes(t *testing.T) {
	for _, tt := range []struct{ name, shape string }{
		{"datetime.DurationParts", `{"kind":"Tuple","items":[{"kind":"Int"},{"kind":"Int"}]}`},
		{"set.New", `{"kind":"Set","element":{"kind":"union","options":[{"kind":"String"},{"kind":"Int"},{"kind":"Bool"}]}}`},
		{"math.Max", `{"kind":"Int"}`},
		{"text.TryLines", `{"kind":"text result stream","element":{"kind":"Result","success":{"kind":"String"}}}`},
		{"regex.FindFirst", `{"kind":"Dict","fields":[{"name":"found","shape":{"kind":"Bool"}},{"name":"text","shape":{"kind":"String"}},{"name":"groups","shape":{"kind":"List","element":{"kind":"Dict","fields":[{"name":"name","shape":{"kind":"String"}},{"name":"matched","shape":{"kind":"Bool"}},{"name":"text","shape":{"kind":"String"}}]}}}]}`},
	} {
		var expected any
		if err := json.Unmarshal([]byte(tt.shape), &expected); err != nil {
			t.Fatal(err)
		}
		c := descriptorContract(t, tt.name)
		if got := c["returns"].([]any)[0]; !reflect.DeepEqual(got, expected) {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
	d, err := Document("datetime.Timestamp")
	if err != nil {
		t.Fatal(err)
	}
	e := d.Packages[0].Exports[0]
	c := descriptorContract(t, "datetime.Timestamp")
	if e.Kind != "type" || e.Arguments != nil || len(c["returns"].([]any)) != 0 || !reflect.DeepEqual(c["type_shape"], map[string]any{"kind": "datetime.Timestamp"}) {
		t.Fatalf("type misrepresented: %+v %v", e, c)
	}
	for _, name := range []string{"dict.Get", "list.Pop"} {
		f := descriptorContract(t, name)["failures"].(map[string]any)
		if f["recoverable_complete"] != false {
			t.Errorf("%s may forward arbitrary failed Results", name)
		}
	}
}

// An independent guest witness exercises newly described shape families
// together with forwarded Result data and lazy Result streams.
func TestNativeDescriptorRemainingWitness(t *testing.T) {
	src := `pkg main
import collections/dict
import collections/list
import collections/set
import core/result
import datetime
import regex
import io/text
import math
fun Main() {
    let (seconds, nanos) = datetime.DurationParts(datetime.Between(datetime.Parse("2026-01-01T00:00:00Z"), datetime.Parse("2026-01-01T00:00:01.5Z")))
    Println(seconds, nanos)
    let s = set.FromList([1, "x", true])
    Println(set.Contains(s, "x"), Len(s))
    let hit = regex.FindFirst(regex.Compile("(x)"), "x")
    Println(hit["found"], hit["groups"][0]["text"])
    let a = [result.Failure("caller_code", "failure")]
    Println(result.Code(list.Pop(a)), result.Code(list.TryPop(a)))
    Println(result.Code(dict.Get({}, "absent", result.Failure("fallback_code", "failure"))))
    Println(math.Max(1, 2), math.Max(1.5, 2.5))
    for path := ["ok.txt", "missing.txt", "bad.txt"] {
        for item := text.TryLines(path) {
            match item {
                ok(v) { Println(v) }
                err(code, _) { Println(code) }
            }
        }
    }
}`
	files := fstest.MapFS{"ok.txt": {Data: []byte("hello\n")}, "bad.txt": {Data: []byte{0xff}}}
	var out bytes.Buffer
	err := RunEmbedded(context.Background(), EmbeddedOptions{Source: src, Stdout: &out, ReadFS: files})
	const want = "1 500000000\ntrue 3\ntrue x\ncaller_code empty_list\nfallback_code\n2 2.5\nhello\nnot_found\ninvalid_utf8\n"
	if err != nil || out.String() != want {
		t.Fatalf("got %q error %v, want %q", out.String(), err, want)
	}
}
