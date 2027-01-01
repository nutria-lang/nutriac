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
	r := inspectFixture(t, b.String())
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
			key := alias + "." + ex.Name
			if got := d.contract(key); !reflect.DeepEqual(got, contract.Failures) {
				t.Fatalf("%s projected %+v want %+v", key, got, contract.Failures)
			}
		}
	}
}
