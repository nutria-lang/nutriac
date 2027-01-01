package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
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
	var old struct {
		Legacy    map[string]string `json:"legacy_exports"`
		Contracts map[string]string `json:"contracts"`
	}
	if err := json.Unmarshal(nativeContractV059, &old); err != nil {
		t.Fatal(err)
	}
	var source map[string]any
	if err := json.Unmarshal(nativeContractSource, &source); err != nil {
		t.Fatal(err)
	}
	seen, legacySeen := 0, 0
	for _, p := range source["packages"].([]any) {
		pkg := p.(map[string]any)
		for _, export := range pkg["exports"].([]any) {
			e := export.(map[string]any)
			key := pkg["path"].(string) + "." + e["name"].(string)
			if expected, ok := old.Contracts[key]; ok {
				seen++
				if got := contractDigest(t, e["contract"]); got != expected {
					t.Errorf("%s changed v0.59 contract: %s", key, got)
				}
			}
			delete(e, "contract")
			if expected, ok := old.Legacy[key]; ok {
				legacySeen++
				if got := contractDigest(t, e); got != expected {
					t.Errorf("%s changed legacy export metadata: %s", key, got)
				}
			}
		}
	}
	if seen != len(old.Contracts) || seen != 34 {
		t.Fatalf("legacy coverage %d", seen)
	}
	if legacySeen != len(old.Legacy) || legacySeen != 115 {
		t.Fatalf("legacy export coverage %d", legacySeen)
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
