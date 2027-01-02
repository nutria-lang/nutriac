//go:build nutria_experimental_record_invariants && nutria_experimental_typed_json

package compiler

import (
	"io"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestRecordInvariantTypedJSONBoundary(t *testing.T) {
	for _, expr := range []string{
		"let _ = json.Decode(json.Parse(\"{}\"), Finding)",
		"let _ = json.TryDecode(json.Parse(\"[]\"), List[Finding])",
		"let _ = json.Schema(Box)",
		"let f = Finding { firstLine: 1, lastLine: 2 }; let _ = json.Encode(f, Finding)",
		"let f = Finding { firstLine: 1, lastLine: 2 }; let _ = json.TryEncode(f, Finding)",
	} {
		t.Run(expr, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport enc/json\n"+invariantFinding+"record Box { findings: List[Finding] }\nfun Main(){ "+expr+" }\n")
			ds := Check(path, nil).Diagnostics
			if len(ds) == 0 {
				t.Fatal("unsupported boundary passed check")
			}
			invariantDiagnostic(t, ds[0], token.InvalidJSONTarget, "does not yet support invariants")
			invariantDiagnostic(t, Run(path, io.Discard), token.InvalidJSONTarget, "does not yet support invariants")
		})
	}
	// Internal typed contracts are unaffected by the boundary guard.
	path := source(t, t.TempDir(), "main.nutria", "pkg main\n"+invariantFinding+"record Box { findings: List[Finding] }\nfun Main(){ let f = Finding { firstLine: 1, lastLine: 2 }; let b = Box { findings: [f] }; Println(Len(b.findings)) }\n")
	if ds := Check(path, nil).Diagnostics; len(ds) != 0 {
		t.Fatal(ds)
	}
	if err := Run(path, io.Discard); err != nil {
		t.Fatal(err)
	}
}
