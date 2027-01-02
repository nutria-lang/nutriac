package compiler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func findFailure(t testing.TB, c FailureChannel, code string) FailureFinding {
	t.Helper()
	for _, f := range c.Findings {
		if f.Code == code {
			return f
		}
	}
	t.Fatalf("missing failure %q in %+v", code, c)
	return FailureFinding{}
}
func TestFailureInspectionEncounterAndWitness(t *testing.T) {
	root := t.TempDir()
	path := source(t, root, "main.nutria", `pkg main
import strconv
import core/result
fun Main(){ Println(A("oops", 1)) }
fun A(s, n: Int) Int {
    if n > 0 { return B(s, n - 1) }
    return 0
}
fun B(s, n: Int) Int {
    if n > 0 { return A(s, n - 1) }
    match strconv.TryParseInt(s) {
        ok(v) -> return v
        err(code, _) -> return 0
    }
}
fun Custom(code) {
    let _ = result.Failure("review_rejected", "ignored")
    let _ = result.Failure(code, "ignored")
}
fun Unused() {
    let _ = result.Failure("unused_code", "ignored")
}
`)
	report, c := InspectEffects(path)
	if len(c.Diagnostics) > 0 {
		t.Fatal(c.Diagnostics)
	}
	f := findFailure(t, report.Entry.Failures.Recoverable, "invalid_integer")
	if f.Category != "parse" || f.Origin.File != "main.nutria" || f.Origin.Operation != "strconv.TryParseInt" || f.Origin.Line != 11 || len(f.Calls) != 2 || f.Calls[0].Line != 4 || f.Calls[1].Line != 6 {
		t.Fatalf("wrong origin or witness: %+v", f)
	}
	for _, name := range []string{"A", "B"} {
		findFailure(t, findEffect(t, report, name).Failures.Recoverable, "invalid_integer")
	}
	custom := findEffect(t, report, "Custom").Failures.Recoverable
	if custom.Complete || findFailure(t, custom, "review_rejected").Category != "domain" {
		t.Fatal(custom)
	}
	for _, f := range report.Entry.Failures.Recoverable.Findings {
		if f.Code == "unused_code" || f.Code == "review_rejected" {
			t.Fatal(f)
		}
	}
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "0\n" {
		t.Fatalf("handled Result: %s %v", out.String(), err)
	}
	want, _ := json.Marshal(report)
	for i := 0; i < 10; i++ {
		next, c := InspectEffects(path)
		if len(c.Diagnostics) > 0 {
			t.Fatal(c.Diagnostics)
		}
		got, _ := json.Marshal(next)
		if !bytes.Equal(want, got) {
			t.Fatal("nondeterministic report")
		}
	}
}

func TestFailureInspectionFatalVersusResult(t *testing.T) {
	for _, tc := range []struct{ name, program, code string }{
		{"division", `pkg main
fun Divide(n) { Println(10 / n) }
fun Main(){ Divide(0) }`, token.DivisionByZero},
		{"bounds", `pkg main
fun Item(xs, i) { Println(xs[i]) }
fun Main(){ Item([1], 2) }`, token.IndexBounds},
		{"denial", `pkg main
import io/text
fun Main(){ let _ = text.TryLoad("missing.txt") }`, token.FileReadDenied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", tc.program)
			r, c := InspectEffects(path)
			if len(c.Diagnostics) > 0 {
				t.Fatal(c.Diagnostics)
			}
			f := findFailure(t, r.Entry.Failures.Fatal, tc.code)
			if f.Origin.Line == 0 || f.Origin.Column == 0 {
				t.Fatal(f)
			}
			var diag *token.Diagnostic
			err := RunWithOptions(path, io.Discard, RunOptions{AllowRead: []string{}})
			if !errors.As(err, &diag) || diag.Code != tc.code {
				t.Fatalf("got %v want %s", err, tc.code)
			}
			for _, rec := range r.Entry.Failures.Recoverable.Findings {
				if rec.Code == tc.code {
					t.Fatal(rec)
				}
			}
		})
	}
}

func TestFailureInspectionPerChannelBounds(t *testing.T) {
	var b strings.Builder
	b.WriteString("pkg main\nimport core/result\nfun Main(){ F0() }\n")
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&b, "fun F%d(){ F%d() }\n", i, i+1)
	}
	b.WriteString("fun F12(){\n")
	for i := 0; i < failureMaxIdentities+6; i++ {
		fmt.Fprintf(&b, "let _ = result.Failure(\"e_%d\",\"\")\n", i)
	}
	b.WriteString("}\n")
	path := source(t, t.TempDir(), "main.nutria", b.String())
	r, checked := InspectEffects(path)
	projected, pc := InspectEntryEffects(path)
	if len(checked.Diagnostics) > 0 || len(pc.Diagnostics) > 0 || !reflect.DeepEqual(r.Entry, projected.Entry) {
		t.Fatal(checked.Diagnostics, pc.Diagnostics, r.Entry, projected.Entry)
	}
	c := r.Entry.Failures.Recoverable
	if c.Complete || !c.Truncated || len(c.Findings) != failureMaxIdentities {
		t.Fatalf("unbounded or hidden cutoff: %+v", c)
	}
	f := findFailure(t, c, "e_0")
	if !f.WitnessTruncated || len(f.Calls) != failureMaxCalls || f.Origin.Operation != "result.Failure" || f.Calls[0].Line != 3 {
		t.Fatal(f)
	}
	if r.ExecutionConstraints == nil || len(r.ExecutionConstraints.Categories) != 2 {
		t.Fatal(r.ExecutionConstraints)
	}
}

func TestFailureInspectionUnknownCallbackAndUnusedClosure(t *testing.T) {
	r := inspectFixture(t, `pkg main
import collections/list
import strconv
fun Main(){ Known(); Uncalled(); Dynamic(Known) }
fun Known(){
    let sorter=list.Sorted
    let pred=fun(a,b) { let _ = strconv.TryParseInt("bad"); return a<b }
    let _=sorter([2,1],pred)
}
fun Uncalled(){ let f=fun(){ let _=strconv.TryParseFloat("bad") } }
fun Dynamic(f){ f() }
`)
	findFailure(t, r.Entry.Failures.Recoverable, "invalid_integer")
	if r.Entry.Failures.Recoverable.Complete || r.Entry.Failures.Fatal.Complete || !r.Entry.Unknown {
		t.Fatal(r.Entry)
	}
	for _, f := range r.Entry.Failures.Recoverable.Findings {
		if f.Code == "invalid_float" {
			t.Fatal(f)
		}
	}
}

// The installed registry is authoritative on each build. Compare every
// installed function's failure projection with the existing doc catalog.
func TestFailureInspectionNativeCatalogProjection(t *testing.T) {
	d := newFailureDiscovery("", false)
	paths := []string{"builtin"}
	for _, pkg := range standardPackages {
		paths = append(paths, pkg.path)
	}
	for _, path := range paths {
		doc, diag := Document(path)
		if diag != nil {
			t.Fatal(diag)
		}
		alias := docPackageName(path)
		if path == "builtin" {
			alias = "core"
		}
		for _, ex := range doc.Packages[0].Exports {
			if ex.Kind != "function" {
				continue
			}
			var contract struct {
				Failures *nativeFailureContract `json:"failures"`
			}
			if len(ex.Contract) > 0 {
				if err := json.Unmarshal(ex.Contract, &contract); err != nil {
					t.Fatal(err)
				}
			}
			if contract.Failures != nil {
				contract.Failures.result = strings.HasSuffix(ex.Signature, ") Result")
				_, section := docSection(standardDocs, path)
				_, _, contract.Failures.argumentRule, _, _ = docExportLine(section, path, ex.Name, "(")
			}
			key := alias + "." + ex.Name
			got := d.contract(key)
			if recordInvariantsEnabled && typedJSONEnabled && path == "enc/json" && (ex.Name == "Decode" || ex.Name == "Encode") {
				// Native documentation describes all outcomes possible on
				// the installed build. The discovery cache retains the
				// unconditional contract; its target-aware walker adds
				// N3045 only to a strict decode of an invariant-bearing
				// target. Compare the installed projection without
				// mutating the immutable cache.
				projected := *got
				projected.FatalCodes = append(append([]string(nil), got.FatalCodes...), token.RecordInvariantViolation)
				projected.FatalCategories = append(append([]string(nil), got.FatalCategories...), "contract")
				got = &projected
			}
			if !reflect.DeepEqual(got, contract.Failures) {
				t.Fatalf("%s projected %+v want %+v", key, got, contract.Failures)
			}
		}
	}
}

func noFailure(t testing.TB, c FailureChannel, code string) {
	t.Helper()
	for _, f := range c.Findings {
		if f.Code == code {
			t.Fatalf("unexpected %s: %+v", code, f)
		}
	}
}

func TestFailureInspectionResolvedArity(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		wrong      bool
	}{
		{"alias missing", "let callback = One; let _ = callback()", true},
		{"alias extra", "let callback = One; let _ = callback(1,2)", true},
		{"alias valid", "let callback = One; let _ = callback(1)", false},
		{"method valid", "let b = Box {x: 1}; let _ = b.Get(1)", false},
		{"closure missing", "let callback = fun(x) { return 1 }; let _ = callback()", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file := source(t, t.TempDir(), "main.nutria", "pkg main\nrecord Box { x }\nfun Box::Get(self, n) { return 1 }\nfun One(x) { return 1 }\nfun Main(){ "+tc.body+" }")
			report, checked := InspectEffects(file)
			if len(checked.Diagnostics) != 0 {
				t.Fatal(checked.Diagnostics)
			}
			err := Run(file, io.Discard)
			if tc.wrong {
				var d *token.Diagnostic
				if !errors.As(err, &d) || d.Code != token.ArgumentCount {
					t.Fatalf("runtime oracle: %v", err)
				}
				f := findFailure(t, report.Entry.Failures.Fatal, d.Code)
				if f.Origin.Line != d.At.Line || f.Origin.Column != d.At.Column || f.Origin.Operation != "call_arity" {
					t.Fatalf("wrong caller site: %+v vs %+v", f, d)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				noFailure(t, report.Entry.Failures.Fatal, token.ArgumentCount)
				if tc.name == "alias valid" && (!report.Entry.Failures.Fatal.Complete || len(report.Entry.Failures.Fatal.Findings) != 0) {
					t.Fatal(report.Entry)
				}
			}
		})
	}
}
func TestFailureInspectionResultDiscard(t *testing.T) {
	for _, tc := range []struct {
		body    string
		discard bool
	}{
		{`strconv.TryParseInt("42")`, true},
		{`let f = strconv.TryParseInt; f("bad")`, true},
		{`let r = strconv.TryParseInt("42"); r`, true},
		{`let f = Parse; f("42")`, true},
		{`let _ = strconv.TryParseInt("42")`, false},
		{`let r = strconv.TryParseInt("42"); let _ = r`, false},
		{`Println("ok"); 42`, false},
		{`let r = strconv.TryParseInt("42"); r = 1; r`, false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", "pkg main\nimport strconv\nfun Parse(s: String) Result { return strconv.TryParseInt(s) }\nfun Main(){ "+tc.body+" }")
			r, c := InspectEffects(path)
			if len(c.Diagnostics) > 0 {
				t.Fatal(c.Diagnostics)
			}
			err := Run(path, io.Discard)
			if tc.discard {
				var d *token.Diagnostic
				if !errors.As(err, &d) || d.Code != token.DiscardedResult {
					t.Fatal(err)
				}
				f := findFailure(t, r.Entry.Failures.Fatal, d.Code)
				if f.Origin.Line != d.At.Line || f.Origin.Column != d.At.Column || f.Origin.Operation != "result_discard" {
					t.Fatal(f, d)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				noFailure(t, r.Entry.Failures.Fatal, token.DiscardedResult)
			}
		})
	}
}
func TestFailureInspectionIndexedArithmetic(t *testing.T) {
	for _, tc := range []struct{ body, code string }{
		{`let xs=[1]; let n=0; xs[0] /= n`, token.DivisionByZero},
		{`let xs=[1]; let n="bad"; xs[0] -= n`, token.InvalidArithmeticOperands},
		{`let xs=[1]; xs[2] = 0`, token.IndexBounds},
	} {
		path := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main(){ "+tc.body+" }")
		r, c := InspectEffects(path)
		if len(c.Diagnostics) > 0 {
			t.Fatal(c.Diagnostics)
		}
		var d *token.Diagnostic
		if err := Run(path, io.Discard); !errors.As(err, &d) || d.Code != tc.code {
			t.Fatalf("%s: %v", tc.body, err)
		}
		findFailure(t, r.Entry.Failures.Fatal, tc.code)
		findFailure(t, r.Entry.Failures.Fatal, token.IndexBounds)
		if tc.code == token.IndexBounds {
			noFailure(t, r.Entry.Failures.Fatal, token.DivisionByZero)
		}
	}
}
func TestFailureInspectionRunnerProjection(t *testing.T) {
	r := inspectFixture(t, `pkg main
import (io/text, enc/json, datetime, net/http)
fun Main(){
    let _ = text.TryLoad("missing")
    let _ = text.TryCreate("new","")
    let _ = json.Load("missing")
    let _ = http.TryGetJSON("https://example.invalid")
    let _ = datetime.Now()
}`)
	c := r.Entry.Failures.Fatal
	for _, code := range []string{token.FileReadDenied, token.FileCreateDenied, token.NetworkDenied, token.ClockDenied} {
		findFailure(t, c, code)
	}
	for _, code := range []string{token.EmbeddedDenied, token.EmbeddedNotFound, token.MissingHTTPFixture} {
		noFailure(t, c, code)
	}
}
func TestFailureInspectionCallbackCallsite(t *testing.T) {
	for _, callback := range []string{"Sorted", "ParallelMap", "ParallelFilter"} {
		if callback != "Sorted" && !parallelExperimentEnabled {
			continue
		}
		f := "fun Compare(a,b){ let _=strconv.TryParseInt(\"bad\"); return true }"
		if callback != "Sorted" {
			f = "fun Compare(a){ let _=strconv.TryParseInt(\"bad\"); return true }"
		}
		src := "pkg main\nimport (collections/list,strconv)\n" + f + "\nfun Main(){\n    let _=list." + callback + "(\n        [1,2],\n        Compare)\n}\n"
		r := inspectFixture(t, src)
		w := findFailure(t, r.Entry.Failures.Recoverable, "invalid_integer")
		if len(w.Calls) != 1 || w.Calls[0].Line != 5 || w.Calls[0].Column != len("    let _=list."+callback)+1 {
			t.Fatalf("wrong %s call witness %+v", callback, w)
		}
	}
}

func TestFailureInspectionNativeCacheConcurrent(t *testing.T) {
	sourcePath := source(t, t.TempDir(), "main.nutria", `pkg main
import (io/text,strconv)
fun Main(){ let _=text.TryLoad("data"); strconv.TryParseInt("bad") }
`)
	want, check := InspectEffects(sourcePath)
	if len(check.Diagnostics) > 0 {
		t.Fatal(check.Diagnostics)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		i := i // Go 1.21 loop capture
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			got, c := InspectEffects(sourcePath)
			gotJSON, err := json.Marshal(got)
			if err != nil || len(c.Diagnostics) > 0 || !bytes.Equal(gotJSON, wantJSON) {
				t.Fatal(c.Diagnostics, got)
			}
			// Returned findings are detached from cached contract metadata.
			got.Entry.Failures.Fatal.Findings[0].Code = "changed"
			next, c := InspectEffects(sourcePath)
			nextJSON, err := json.Marshal(next)
			if err != nil || len(c.Diagnostics) > 0 || !bytes.Equal(nextJSON, wantJSON) {
				t.Fatal(c.Diagnostics, next)
			}
			d := newFailureDiscovery("", false)
			if d.contract("strconv.TryParseInt") != newFailureDiscovery("", true).contract("strconv.TryParseInt") {
				t.Fatal("contract not reused")
			}
			miss := fmt.Sprintf("text.DoesNotExist%d", i)
			if d.contract(miss) != nil {
				t.Fatal("unexpected contract")
			}
			nativeFailureCache.Lock()
			_, cached := nativeFailureCache.contracts[miss]
			nativeFailureCache.Unlock()
			if cached {
				t.Fatal("unresolved key escaped into process cache")
			}
		})
	}
}

func TestFailureInspectionEntryProjection(t *testing.T) {
	for _, tc := range []struct {
		src   string
		valid bool
	}{
		{`pkg main
import core/result
fun Main(){ A(); C(); Dynamic(A) }
fun Dynamic(f){ f() }
fun C(){ let _=result.Failure("second","") }
fun A(){ let _=result.Failure("first",""); B() }
fun B(){ let _=result.Failure("second",""); A() }
fun Unused(){ let _=result.Failure("unused","") }`, true},
		{`pkg main
import collections/list
fun Main(){ let _=list.Sorted([1,2],fun(a,b){ return a<b }) }
fun Unused(){ Println("unused") }`, true},
		{`pkg main
fun Main(){}
fun Unused(){ unknown() }`, false},
	} {
		p := source(t, t.TempDir(), "main.nutria", tc.src)
		full, fc := InspectEffects(p)
		entry, ec := InspectEntryEffects(p)
		if !reflect.DeepEqual(fc.Diagnostics, ec.Diagnostics) {
			t.Fatal(fc.Diagnostics, ec.Diagnostics)
		}
		if (len(fc.Diagnostics) == 0) != tc.valid {
			t.Fatalf("unexpected fixture validity: %v", fc.Diagnostics)
		}
		if !tc.valid {
			if !reflect.DeepEqual(full, EffectReport{}) || !reflect.DeepEqual(entry, EffectReport{}) {
				t.Fatal("partial invalid projection")
			}
			continue
		}
		if full.EntryOnly || !entry.EntryOnly || entry.Functions == nil || len(entry.Functions) != 0 || len(full.Functions) < 2 ||
			!reflect.DeepEqual(full.Entry, entry.Entry) || !reflect.DeepEqual(full.ExecutionConstraints, entry.ExecutionConstraints) || full.SchemaVersion != entry.SchemaVersion {
			t.Fatal(full, entry)
		}
		out, err := json.Marshal(entry)
		if err != nil || !bytes.Contains(out, []byte(`"entry_only":true`)) || !bytes.Contains(out, []byte(`"functions":[]`)) {
			t.Fatal(string(out), err)
		}
		out, err = json.Marshal(full)
		if err != nil || bytes.Contains(out, []byte(`"entry_only"`)) {
			t.Fatal(string(out), err)
		}
	}
}

func TestFailureInspectionCategoryMapping(t *testing.T) {
	for _, group := range []struct {
		want  string
		codes []string
	}{
		{"parse", []string{"invalid_integer", "invalid_float", "invalid_json", "invalid_jsonpath", "invalid_pattern", "invalid_timestamp"}},
		{"absent_data", []string{"not_found", "empty_list"}},
		{"bounds", []string{"out_of_range", "timestamp_out_of_range"}},
		{"resource_limit", []string{"response_too_large", "timestamp_too_long"}},
		{"external_operation", []string{"io_error", "http_status", "redirect", "request_failed", "timeout", "already_exists"}},
		{"contract", []string{"invalid_json_shape", "invalid_json_value", "invalid_shape"}},
		{"invalid_input", []string{"invalid_code_point", "invalid_code_point_count", "invalid_rule", "invalid_url", "invalid_utf8", "offset_zone_mismatch", "unknown_time_zone", "unsupported_annotation", "unsupported_leap_second", "unsupported_precision"}},
		{"unknown", []string{"", "N3001|N3028", "invalid", "N3099", "not_found|empty_list"}},
	} {
		for _, code := range group.codes {
			if got := recoverableFailureCategory(code); got != group.want {
				t.Fatalf("%s: got %s want %s", code, got, group.want)
			}
		}
	}
	for _, group := range []struct {
		want  string
		codes []string
	}{
		{"contract", []string{token.ContractMismatch, token.ReturnContractMismatch, token.InvalidJSONShape, token.InvalidJSONTarget}},
		{"bounds", []string{token.IndexBounds}},
		{"invalid_value", []string{token.DivisionByZero, token.InvalidArithmeticOperands, token.InvalidBitwise, token.UnknownRecordMember, token.RecordUpdateBase}},
		{"argument", []string{token.ArgumentCount, token.InvalidValueType}},
		{"capability_denial", []string{token.NetworkDenied, token.EmbeddedDenied, token.FileReadDenied, token.FileCreateDenied, token.ClockDenied}},
		{"parse", []string{token.InvalidRegex, token.InvalidGlob, token.InvalidJSONDocument, token.InvalidDatetime}},
		{"invalid_input", []string{token.NumericConversion, token.InvalidClosure, token.InvalidRepeat, token.InvalidRandom, token.InvalidSplit, token.InvalidTrimSpace, token.InvalidJoin, token.InvalidStdin, token.InvalidTextMatch, token.InvalidEnvLookup, token.InvalidTextReplace, token.InvalidTextFormat, token.InvalidCodePoint, token.InvalidResultCode}},
		{"result_state", []string{token.DiscardedResult, token.ResultComparison}},
		{"assertion", []string{token.TestAssertion}},
		{"resource_limit", []string{token.JSONDocumentLimit, token.StepLimit, token.EmbeddedStepLimit}},
		{"absent_data", []string{token.EmbeddedNotFound}},
		{"program_failure", []string{token.EmbeddedRuntime, token.ProgramFailure}},
		{"runtime_availability", []string{token.MissingHTTPFixture}},
		{"unknown", []string{"", "N3001|N3028", "invalid", "N3099", "not_found|empty_list"}},
	} {
		for _, code := range group.codes {
			if got := fatalFailureCategory(code); got != group.want {
				t.Fatalf("%s: got %s want %s", code, got, group.want)
			}
		}
	}
}

func TestFailureInspectionUnreachableCallee(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		wrong      bool
	}{
		{"missing", "let f = One; let _ = f()", true},
		{"extra with argument failure", "let f = One; let _ = f(Arg(), 2)", true},
		{"valid", "let f = One; let _ = f(Arg())", false},
		{"wrong and valid", "let f = One; let _ = f(Arg()); let _ = f()", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", `pkg main
import core/result
fun One(x) { let _ = result.Failure("body_only", ""); Println("body"); return 1 }
fun Arg() { let _ = result.Failure("arg_only", ""); Println("argument"); return 1 }
fun Main(){ `+tc.body+" }")
			r, c := InspectEffects(path)
			if len(c.Diagnostics) != 0 {
				t.Fatal(c.Diagnostics)
			}
			f := r.Entry.Failures
			var out bytes.Buffer
			err := Run(path, &out)
			if tc.wrong {
				var d *token.Diagnostic
				if !errors.As(err, &d) || d.Code != token.ArgumentCount {
					t.Fatal(err)
				}
				findFailure(t, f.Fatal, token.ArgumentCount)
			} else if err != nil {
				t.Fatal(err)
			}
			if tc.name == "missing" || tc.name == "extra with argument failure" {
				noFailure(t, f.Recoverable, "body_only")
				if strings.Contains(out.String(), "body") {
					t.Fatal(out.String())
				}
			} else {
				findFailure(t, f.Recoverable, "body_only")
			}
			if strings.Contains(tc.body, "Arg()") {
				findFailure(t, f.Recoverable, "arg_only")
				if !strings.Contains(out.String(), "argument") {
					t.Fatal(out.String())
				}
			}
			findFailure(t, findEffect(t, r, "One").Failures.Recoverable, "body_only")
			if !strings.Contains(strings.Join(r.Entry.Effects, ","), "stdout.write") {
				t.Fatal("legacy effects changed", r.Entry)
			}
		})
	}
}

// The ordinary and embedded runners share the same source cases.
const boundaryFixture = `pkg main
import (core/result, collections/list)
fun Make(x: String) Result { return result.Failure("body_only","") }
fun Unknown(f) { f() }
fun CompareBad(x) Bool { let _ = result.Failure("compare_only",""); return true }
fun CompareGood(x,y) Bool { let _ = result.Failure("compare_only",""); return x < y }
fun Arg() String { let _ = result.Failure("arg_only",""); return "domain_only" }
fun Main(){ BODY }
`

var boundaryCases = []struct {
	name, body, fatal, absent, present string
	legacyUnknown                      bool
}{
	{"wrong result", `let f=Make; f()`, token.ArgumentCount, "body_only", "", false},
	{"wrong result arg", `let f=Make; f(Arg(), "extra")`, token.ArgumentCount, "body_only", "arg_only", false},
	{"native alias", `let f=result.Failure; f("domain_only")`, token.ArgumentCount, "domain_only", "", false},
	{"native alias extra", `let f=result.Failure; f("domain_only", "", Arg())`, token.ArgumentCount, "domain_only", "arg_only", false},
	{"bad comparator", `let _=list.Sorted([2,1],CompareBad)`, "", "compare_only", "", false},
	{"bad alias comparator", `let f=list.Sorted; let _=f([2,1],CompareBad)`, "", "compare_only", "", false},
	{"unknown unreachable", `let f=Unknown; let _=f()`, token.ArgumentCount, "", "", true},
	{"valid result discard", `let f=Make; f("x")`, token.DiscardedResult, "", "body_only", false},
	{"valid native discard", `let f=result.Failure; f("domain_only","")`, token.DiscardedResult, "", "domain_only", false},
	{"valid comparator", `let _=list.Sorted([2,1],CompareGood)`, "ok", "", "compare_only", false},
	{"reachable unknown", `let f=Unknown; let _=f(CompareBad)`, token.ArgumentCount, "", "", true},
}

func checkBoundaryReport(t *testing.T, summary EffectSummary, tc int, embedded bool, err error) {
	t.Helper()
	c := boundaryCases[tc]
	f := summary.Failures
	if c.fatal == "ok" {
		if err != nil {
			t.Fatal(err)
		}
	} else {
		var d *token.Diagnostic
		want := c.fatal
		if embedded && want == "" {
			want = token.EmbeddedRuntime
		}
		if !errors.As(err, &d) || d.Code != want {
			t.Fatalf("runtime oracle want %q: %v", want, err)
		}
		if want != "" && c.name != "reachable unknown" {
			findFailure(t, f.Fatal, want)
		}
	}
	if c.fatal != token.DiscardedResult {
		noFailure(t, f.Fatal, token.DiscardedResult)
	}
	if c.absent != "" {
		noFailure(t, f.Recoverable, c.absent)
	}
	if c.present != "" {
		findFailure(t, f.Recoverable, c.present)
	}
	if summary.Unknown != c.legacyUnknown {
		t.Fatalf("legacy unknown changed: %+v", summary)
	}
	if c.name == "unknown unreachable" && (!f.Recoverable.Complete || !f.Fatal.Complete) {
		t.Fatal("rejected call inherited unknown", f)
	}
	if c.name == "reachable unknown" && (f.Recoverable.Complete || f.Fatal.Complete) {
		t.Fatal("reachable unresolved target marked complete", f)
	}
}

func TestFailureInspectionCallBoundaries(t *testing.T) {
	for i, tc := range boundaryCases {
		t.Run(tc.name, func(t *testing.T) {
			path := source(t, t.TempDir(), "main.nutria", strings.ReplaceAll(boundaryFixture, "BODY", tc.body))
			r, c := InspectEffects(path)
			if len(c.Diagnostics) != 0 {
				t.Fatal(c.Diagnostics)
			}
			checkBoundaryReport(t, r.Entry, i, false, Run(path, io.Discard))
		})
	}
}

func TestFailureInspectionInvalidTransformCallbacks(t *testing.T) {
	if !parallelExperimentEnabled {
		t.Skip("collection transforms unavailable")
	}
	for _, name := range []string{"Map", "Filter", "ParallelMap", "ParallelFilter"} {
		t.Run(name, func(t *testing.T) {
			src := `pkg main
import (collections/list, core/result)
fun Bad(x,y) Bool { let _=result.Failure("body_only",""); return true }
fun Main(){ let _=list.` + name + `([1,2],Bad) }`
			path := source(t, t.TempDir(), "main.nutria", src)
			r, c := InspectEffects(path)
			if len(c.Diagnostics) != 0 {
				t.Fatal(c.Diagnostics)
			}
			var d *token.Diagnostic
			if err := Run(path, io.Discard); !errors.As(err, &d) || !strings.Contains(d.Message, "one parameter") {
				t.Fatal(err)
			}
			noFailure(t, r.Entry.Failures.Recoverable, "body_only")
			found := false
			for _, f := range r.Entry.Failures.Fatal.Findings {
				if f.Category == "callback" && f.Origin.Operation == "callback_arity" {
					found = true
				}
			}
			// The catalog's bounded callback category can already own the
			// witness; the body-only recoverable code must never propagate.
			if !found {
				for _, f := range r.Entry.Failures.Fatal.Findings {
					if f.Category == "callback" {
						found = true
					}
				}
			}
			if !found {
				t.Fatal(r.Entry.Failures)
			}
		})
	}
}

const acceptedThenRejectedNative = `pkg main
import core/result
fun Main() {
    let f = result.Failure
    let _ = f("valid", "message")
    let _ = f("wrong")
}
`

func assertRejectedCallWitness(t *testing.T, s EffectSummary, err error, line int) {
	t.Helper()
	var diag *token.Diagnostic
	if !errors.As(err, &diag) || diag.Code != token.ArgumentCount || diag.At.Line != line {
		t.Fatalf("runtime oracle: %v", err)
	}
	w := findFailure(t, s.Failures.Fatal, token.ArgumentCount)
	if w.Origin.Line != diag.At.Line || w.Origin.Column != diag.At.Column || w.Origin.Operation != "call_arity" {
		t.Fatalf("wrong arity witness: %+v; runtime: %+v", w, diag)
	}
}

func TestFailureInspectionNativeArityWitness(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", acceptedThenRejectedNative)
	full, c := InspectEffects(path)
	if len(c.Diagnostics) != 0 {
		t.Fatal(c.Diagnostics)
	}
	assertRejectedCallWitness(t, full.Entry, Run(path, io.Discard), 6)
	findFailure(t, full.Entry.Failures.Recoverable, "valid")
	noFailure(t, full.Entry.Failures.Recoverable, "wrong")
	entry, c := InspectEntryEffects(path)
	if len(c.Diagnostics) != 0 || !reflect.DeepEqual(full.Entry, entry.Entry) {
		t.Fatal(c.Diagnostics, entry)
	}
	// Without the bad call there must be no N3025 at all. Other native
	// validation codes (e.g. invalid code or value type) remain discoverable.
	valid := strings.ReplaceAll(acceptedThenRejectedNative, `    let _ = f("wrong")`, "")
	r := inspectFixture(t, valid)
	noFailure(t, r.Entry.Failures.Fatal, token.ArgumentCount)
	findFailure(t, r.Entry.Failures.Fatal, token.InvalidResultCode)
	findFailure(t, r.Entry.Failures.Fatal, token.InvalidValueType)
}
