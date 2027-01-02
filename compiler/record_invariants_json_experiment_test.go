//go:build nutria_experimental_record_invariants && nutria_experimental_typed_json

package compiler

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestRecordInvariantTypedJSONBoundary(t *testing.T) {
	src := "pkg main\nimport enc/json\nimport core/result\n" + invariantFinding + "fun Main(){\n" +
		"let f = json.Decode(json.Parse(\"{\\\"firstLine\\\":1,\\\"lastLine\\\":2}\"), Finding)\n" +
		"Println(json.Encode(f, Finding))\n" +
		"let r = json.TryDecode(json.Parse(\"{\\\"firstLine\\\":0,\\\"lastLine\\\":-1}\"), Finding)\n" +
		"let e = result.Details(r)[\"errors\"]\n" +
		"Println(result.Code(r), e[0][\"invariant\"][\"name\"], e[1][\"invariant\"][\"expression\"])\n}\n"
	got, err := runTypedJSONGuest(t, src)
	if err != nil || got != "{\"firstLine\":1,\"lastLine\":2}\ninvalid_shape positive lastLine >= firstLine\n" {
		t.Fatalf("%q %v", got, err)
	}
	path := source(t, t.TempDir(), "main.nutria", "pkg main\n"+invariantFinding+"fun Main(){}\n")
	m := &machine{}
	pkg, at := m.preparePackage(path, &bytes.Buffer{}, false)
	target, _ := shapeFromText(pkg, nil, "List[Finding]")
	raw := `[{"firstLine":0,"lastLine":-1},{"firstLine":"bad","lastLine":-2},{"firstLine":3,"lastLine":2}]`
	doc := parseDocument(m, at, raw)
	r := decodeDocumentCall(true)(m, at, []any{doc, target}).(inputResult)
	if r.value != nil || r.failure == nil || r.failure.code != "invalid_shape" {
		t.Fatalf("%+v", r)
	}
	all := append([]documentDiagnostic{*r.failure.details}, r.failure.moreDetails...)
	if len(all) != 4 || all[0].path != "/0" || all[0].invariant.name != "positive" ||
		all[1].invariant.name != "ordered" || all[2].path != "/1/firstLine" || all[2].invariant != nil ||
		all[3].path != "/2" || all[3].invariant.name != "ordered" ||
		raw[all[0].start:all[0].end] != `{"firstLine":0,"lastLine":-1}` {
		t.Fatalf("%+v", all)
	}
	_, fail := captureJSON91(func() any { return decodeDocumentCall(false)(m, at, []any{doc, target}) })
	d := invariantDiagnostic(t, fail.(error), token.RecordInvariantViolation, "positive")
	if !strings.Contains(d.Details[0], `"/0"`) {
		t.Fatal(d.Details)
	}
	raw = "[" + strings.Repeat(`{"firstLine":0,"lastLine":-1},`, 20) + `{"firstLine":0,"lastLine":-1}]`
	r = decodeDocumentCall(true)(m, at, []any{parseDocument(m, at, raw), target}).(inputResult)
	if len(r.failure.moreDetails) != 15 || !r.failure.detailsTruncated {
		t.Fatalf("%+v", r.failure)
	}
	// A deliberately forged internal value exercises encoding's defensive check.
	shape, _ := shapeFromText(pkg, nil, "Finding")
	forged := newRecordValue(shape.record, 2)
	forged.values[0] = int64(0)
	forged.values[1] = int64(-1)
	r = encodeTypedJSONCall(true)(m, at, []any{forged, shape}).(inputResult)
	if r.value != nil || r.failure.details.invariant.name != "positive" || len(r.failure.moreDetails) != 1 {
		t.Fatalf("%+v", r)
	}
	_, fail = captureJSON91(func() any { return encodeTypedJSONCall(false)(m, at, []any{forged, shape}) })
	invariantDiagnostic(t, fail.(error), token.RecordInvariantViolation, "positive")
}

func TestRecordInvariantContractSchema(t *testing.T) {
	const base = "pkg main\n" + invariantFinding + "record Wrapper { findings: List[Finding] }\nrecord Rule { x: Int, y: Int, flag: Bool, invariant mixed: flag || x >= y }\nrecord Threshold { x: Int, invariant bounded: x > 0 && x < 5 }\nfun Main(){}\n"
	p := source(t, t.TempDir(), "main.nutria", base)
	m := &machine{}
	pkg, at := m.preparePackage(p, &bytes.Buffer{}, false)
	contract := func(name string, profile ...string) *ordered {
		target, err := shapeFromText(pkg, nil, name)
		if err != nil {
			t.Fatal(err)
		}
		args := []any{target}
		if len(profile) > 0 {
			args = append(args, profile[0])
		}
		return schemaDocumentCall(m, at, args).(*ordered)
	}
	get := func(o *ordered, key string) *ordered { return o.items[key].(*ordered) }
	c := contract("Finding")
	if got := get(get(get(c, "schema"), "properties"), "firstLine").items["minimum"]; got != int64(1) {
		t.Fatal(got)
	}
	entries := c.items["invariants"].(*list)
	first, second := entries.item(0).(*ordered), entries.item(1).(*ordered)
	if entries.length() != 2 || first.items["jsonSchemaRepresentable"] != true || second.items["jsonSchemaRepresentable"] != false ||
		second.items["name"] != "ordered" || second.items["expression"] != "lastLine >= firstLine" {
		t.Fatal(first, second)
	}
	nested := contract("Wrapper").items["invariants"].(*list)
	if nested.item(0).(*ordered).items["schemaPath"] != "/properties/findings/items" {
		t.Fatal(nested)
	}
	c = contract("Rule")
	if c.items["invariants"].(*list).item(0).(*ordered).items["jsonSchemaRepresentable"] != false ||
		get(c, "schema").items["allOf"] != nil {
		t.Fatal("partially exported OR")
	}
	c = contract("Threshold", "exact_invariants")
	if get(c, "schema").items["allOf"] == nil {
		t.Fatal("missing compound constraint")
	}
	_, fail := captureJSON91(func() any { return contract("Finding", "exact_invariants") })
	invariantDiagnostic(t, fail.(error), token.InvalidJSONTarget, "Finding.ordered")
	// Verify the exported metadata is detached from the immutable declaration.
	first.put("expression", "changed")
	if got := contract("Finding").items["invariants"].(*list).item(0).(*ordered).items["expression"]; got != "firstLine > 0" {
		t.Fatal(got)
	}
}

func TestRecordInvariantContractMetadataBound(t *testing.T) {
	var src strings.Builder
	src.WriteString("pkg main\nrecord Leaf { x: Int, invariant positive: x > 0 }\n")
	prev := "Leaf"
	for n := 0; n < 9; n++ {
		name := fmt.Sprintf("Layer%d", n)
		fmt.Fprintf(&src, "record %s { a: %s, b: %s }\n", name, prev, prev)
		prev = name
	}
	src.WriteString("fun Main(){}\n")
	p := source(t, t.TempDir(), "main.nutria", src.String())
	m := &machine{}
	pkg, at := m.preparePackage(p, &bytes.Buffer{}, false)
	shape, _ := shapeFromText(pkg, nil, prev)
	_, fail := captureJSON91(func() any { return schemaDocumentCall(m, at, []any{shape}) })
	invariantDiagnostic(t, fail.(error), token.JSONDocumentLimit, "metadata exceeds limit")
}

func TestRecordInvariantTypedJSONInspection(t *testing.T) {
	const src = "pkg main\nimport enc/json\n" + invariantFinding +
		"record Plain { x: Int }\nfun DecodeFinding(s: String) Finding { return json.Decode(json.Parse(s), Finding) }\n" +
		"fun DecodePlain(s: String) Plain { return json.Decode(json.Parse(s), Plain) }\n" +
		"fun TryFinding(s: String) Result { return json.TryDecode(json.Parse(s), Finding) }\n" +
		"fun Main(){ let _ = DecodeFinding(\"{\\\"firstLine\\\":0,\\\"lastLine\\\":1}\") }\n"
	p := source(t, t.TempDir(), "main.nutria", src)
	r, c := InspectEffects(p)
	if len(c.Diagnostics) != 0 {
		t.Fatal(c.Diagnostics)
	}
	f := findFailure(t, r.Entry.Failures.Fatal, token.RecordInvariantViolation)
	d := invariantDiagnostic(t, Run(p, &bytes.Buffer{}), token.RecordInvariantViolation, "Finding.positive")
	if f.Origin.Operation != "json.Decode" || f.Origin.Line != d.At.Line || f.Origin.Column != d.At.Column {
		t.Fatalf("%+v %v", f, d)
	}
	for _, name := range []string{"DecodePlain", "TryFinding"} {
		for _, x := range findEffect(t, r, name).Failures.Fatal.Findings {
			if x.Code == token.RecordInvariantViolation {
				t.Fatalf("%s: %v", name, x)
			}
		}
	}
	findFailure(t, findEffect(t, r, "TryFinding").Failures.Recoverable, "invalid_shape")
}

// Independent finite-domain oracle for the projected subset used below.
// Operates on the emitted schema dictionaries, not on linked predicates.
func acceptsInvariantSchema(s *ordered, value any) bool {
	for _, key := range s.keys {
		v := s.items[key]
		switch key {
		case "properties":
			fields, ok := value.(map[string]any)
			if !ok {
				return false
			}
			props := v.(*ordered)
			for _, field := range props.keys {
				if !acceptsInvariantSchema(props.items[field].(*ordered), fields[field.(string)]) {
					return false
				}
			}
		case "const":
			if value != v {
				return false
			}
		case "minimum":
			if value.(int64) < v.(int64) {
				return false
			}
		case "maximum":
			if value.(int64) > v.(int64) {
				return false
			}
		case "minLength":
			if int64(len([]rune(value.(string)))) < v.(int64) {
				return false
			}
		case "not":
			if acceptsInvariantSchema(v.(*ordered), value) {
				return false
			}
		case "allOf":
			for _, item := range v.(*list).boxed {
				if !acceptsInvariantSchema(item.(*ordered), value) {
					return false
				}
			}
		case "anyOf":
			ok := false
			for _, item := range v.(*list).boxed {
				ok = ok || acceptsInvariantSchema(item.(*ordered), value)
			}
			if !ok {
				return false
			}
		}
	}
	return true
}

func TestRecordInvariantContractFiniteDomain(t *testing.T) {
	const src = "pkg main\nrecord R { x: Int, y: Int, waived: Bool, text: String, invariant bounded: x > 0 && x < 5, invariant nonempty: text != \"\", invariant mixed: waived || x <= y }\nfun Main(){}\n"
	p := source(t, t.TempDir(), "main.nutria", src)
	m := &machine{}
	pkg, at := m.preparePackage(p, &bytes.Buffer{}, false)
	target, _ := shapeFromText(pkg, nil, "R")
	c := schemaDocumentCall(m, at, []any{target}).(*ordered)
	s := c.items["schema"].(*ordered)
	for x := int64(-1); x <= 5; x++ {
		for y := int64(0); y <= 5; y++ {
			for _, w := range []bool{false, true} {
				for _, text := range []string{"", "review", "界"} {
					v := map[string]any{"x": x, "y": y, "waived": w, "text": text}
					projected := x > 0 && x < 5 && text != ""
					valid := projected && (w || x <= y)
					if got := acceptsInvariantSchema(s, v); got != projected {
						t.Fatalf("schema mismatch %v: %v != %v", v, got, projected)
					}
					raw := fmt.Sprintf(`{"x":%d,"y":%d,"waived":%t,"text":%q}`, x, y, w, text)
					r := decodeDocumentCall(true)(m, at, []any{parseDocument(m, at, raw), target}).(inputResult)
					if (r.failure == nil) != valid {
						t.Fatalf("runtime mismatch %v: %+v", v, r)
					}
				}
			}
		}
	}
}

func BenchmarkRecordInvariantJSONBoundary(b *testing.B) {
	const src = "pkg main\nrecord Plain { line: Int, category: String, text: String }\nrecord Finding { line: Int, category: String, text: String, invariant positive: line > 0, invariant category_present: category != \"\", invariant text_present: text != \"\" }\nfun Main(){}\n"
	p := filepath.Join(b.TempDir(), "main.nutria")
	if err := os.WriteFile(p, []byte(src), 0600); err != nil {
		b.Fatal(err)
	}
	m := &machine{}
	pkg, at := m.preparePackage(p, &bytes.Buffer{}, false)
	for _, name := range []string{"Plain", "Finding"} {
		for _, count := range []int{1, 1000} {
			b.Run(fmt.Sprintf("%s/%d", name, count), func(b *testing.B) {
				shape, _ := shapeFromText(pkg, nil, "List["+name+"]")
				raw := "[" + strings.Repeat(`{"line":12,"category":"correctness","text":"Validate input"},`, count-1) + `{"line":12,"category":"correctness","text":"Validate input"}]`
				doc := parseDocument(&machine{}, at, raw)
				call := decodeDocumentCall(true)
				var steps int
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					run := machine{}
					r := call(&run, at, []any{doc, shape}).(inputResult)
					if r.failure != nil {
						b.Fatal(r.failure)
					}
					steps = run.steps
				}
				b.ReportMetric(float64(steps), "steps/op")
			})
		}
	}
}

func TestRecordInvariantTryDecodeBudget(t *testing.T) {
	p := source(t, t.TempDir(), "main.nutria", "pkg main\n"+invariantFinding+"fun Main(){}\n")
	pkg, at := (&machine{}).preparePackage(p, &bytes.Buffer{}, false)
	target, _ := shapeFromText(pkg, nil, "Finding")
	for _, raw := range []string{`{"firstLine":1,"lastLine":2}`, `{"firstLine":0,"lastLine":-1}`} {
		doc := parseDocument(&machine{}, at, raw)
		call := decodeDocumentCall(true)
		full := &machine{}
		want := call(full, at, []any{doc, target}).(inputResult)
		exact := &machine{stepBudgetDelta: full.steps - DefaultRunSteps}
		got := call(exact, at, []any{doc, target}).(inputResult)
		if exact.steps != full.steps || (got.failure == nil) != (want.failure == nil) {
			t.Fatalf("exact boundary %+v", got)
		}
		below := &machine{stepBudgetDelta: full.steps - 1 - DefaultRunSteps}
		_, fail := captureJSON91(func() any { return call(below, at, []any{doc, target}) })
		invariantDiagnostic(t, fail.(error), token.StepLimit, "step limit")
	}
}
