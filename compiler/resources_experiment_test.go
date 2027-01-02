//go:build nutria_experimental_resources

package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func resourceFixture(t *testing.T, body string) (string, EffectReport) {
	t.Helper()
	file := source(t, t.TempDir(), "main.nutria", body)
	r, c := InspectResourceEffects(file, false)
	if len(c.Diagnostics) != 0 {
		t.Fatal(c.Diagnostics)
	}
	return file, r
}
func wantResource(t *testing.T, b ResourceBound, n uint64) {
	t.Helper()
	if b.Kind != "bounded" || b.Upper == nil || *b.Upper != n || b.Expression != nil || len(b.Reasons) != 0 {
		t.Fatalf("want %d, got %+v", n, b)
	}
}
func wantUnknownResource(t *testing.T, b ResourceBound) {
	t.Helper()
	if b.Kind != "unknown" || b.Upper != nil || b.Expression != nil || len(b.Reasons) == 0 {
		t.Fatalf("expected reasoned unknown: %+v", b)
	}
}

// Independent checked evaluator for the public typed expression, not an
// evaluation of the analyzer's internal representation.
func evalResourceOracle(e *ResourceExpression, lengths []uint64) (uint64, bool) {
	if e == nil {
		return 0, false
	}
	switch e.Op {
	case "constant":
		if e.Value != nil {
			return *e.Value, true
		}
	case "entry_length":
		if e.Parameter != nil && *e.Parameter >= 0 && *e.Parameter < len(lengths) {
			return lengths[*e.Parameter], true
		}
	case "add", "multiply", "max":
		if len(e.Args) != 2 {
			return 0, false
		}
		a, ok := evalResourceOracle(e.Args[0], lengths)
		b, valid := evalResourceOracle(e.Args[1], lengths)
		if !ok || !valid || a > (1<<53-1) || b > (1<<53-1) {
			return 0, false
		}
		switch e.Op {
		case "add":
			if (1<<53-1)-a >= b {
				return a + b, true
			}
		case "multiply":
			if a == 0 || b <= (1<<53-1)/a {
				return a * b, true
			}
		case "max":
			return max(a, b), true
		}
	}
	return 0, false
}

const resourcesDuplicate = `pkg main
import collections/list
fun Duplicate(xs: List) List {
    let out = []
    for x := xs {
        list.Append(out, x)
        list.Append(out, x)
    }
    return out
}
`

func TestResourceInspectionLogicalGrowthOracle(t *testing.T) {
	// Run actual Nutria, materializing the exact output length as an
	// independent observable witness. Main's entry literal also creates n
	// elements; Duplicate creates 2n, and only one Println is attempted.
	for n := 0; n <= 12; n++ {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			values := strings.TrimSuffix(strings.Repeat("1,", n), ",")
			path, report := resourceFixture(t, resourcesDuplicate+fmt.Sprintf("fun Main(){Println(Len(Duplicate([%s])))}", values))
			var out bytes.Buffer
			if err := Run(path, &out); err != nil {
				t.Fatal(err)
			}
			actual, err := strconv.ParseUint(strings.TrimSpace(out.String()), 10, 64)
			if err != nil || actual != uint64(2*n) {
				t.Fatal(out.String(), err)
			}
			b := findEffect(t, report, "Duplicate").Resources.ListElements
			bound, ok := evalResourceOracle(b.Expression, []uint64{uint64(n)})
			if !ok || bound != actual {
				t.Fatal(bound, b)
			}
			wantResource(t, report.Entry.Resources.ListElements, actual+uint64(n))
			wantResource(t, report.Entry.Resources.DictEntries, 0)
			wantResource(t, report.Entry.Resources.SetMembers, 0)
			wantResource(t, report.Entry.Resources.ExternalCalls, 1)
			if len(report.Entry.Resources.Operations) != 1 || report.Entry.Resources.Operations[0].Operation != "core.Println" {
				t.Fatal(report.Entry.Resources)
			}
		})
	}
}
func TestResourceInspectionMutationAndBranchOracle(t *testing.T) {
	// Both branches use the same resources in different proportions.
	// Collection length is observed after each creation, even if removed.
	for _, cond := range []string{"true", "false"} {
		path, r := resourceFixture(t, `pkg main
import (collections/list, collections/set)
fun Main(){
    let a = []
    let d = {}
    let s = set.New()
    let count = 0
    for i := 0..<4 {
        list.Append(a, i)
        count = count + Len(a)
        let _ = list.Pop(a)
        d[i] = i
        set.Add(s, i)
    }
    if `+cond+` {let _ = [1,2,3];Println(count)} else {let _ = [1];Println(count);Println(Len(d))}
    Println(Len(s))
}
`)
		var out bytes.Buffer
		if err := Run(path, &out); err != nil {
			t.Fatal(err)
		}
		wantResource(t, r.Entry.Resources.ListElements, 7)
		wantResource(t, r.Entry.Resources.DictEntries, 4)
		wantResource(t, r.Entry.Resources.SetMembers, 4)
		wantResource(t, r.Entry.Resources.ExternalCalls, 3)
		if len(strings.Fields(out.String())) > 3 {
			t.Fatal(out.String())
		}
	}
}
func TestResourceInspectionRecursiveZerosAndUnknowns(t *testing.T) {
	_, r := resourceFixture(t, `pkg main
import collections/list
fun A(x: Int) Int { if x > 0 {return B(x - 1)}; return 0 }
fun B(x: Int) Int { if x > 0 {return A(x - 1)}; return 1 }
fun Grow(n: Int) List {
    if n == 0 {return []}
    let xs = Grow(n - 1)
    list.Append(xs,n)
    return xs
}
fun Main(){let _ = A(4); let _ = Grow(2)}
`)
	a := findEffect(t, r, "A").Resources
	wantResource(t, a.ListElements, 0)
	wantResource(t, a.DictEntries, 0)
	wantResource(t, a.ExternalCalls, 0)
	wantUnknownResource(t, r.Entry.Resources.ListElements)
	wantResource(t, r.Entry.Resources.DictEntries, 0)
	wantResource(t, r.Entry.Resources.SetMembers, 0)
	wantResource(t, r.Entry.Resources.ExternalCalls, 0)
}
func TestResourceInspectionAliasAndUnknownCall(t *testing.T) {
	_, r := resourceFixture(t, `pkg main
import collections/list
fun Grow(xs: List) List {
    let alias = xs
    list.Append(alias, 1)
    let out = []
    for x := xs {list.Append(out,x)}
    return out
}
fun Dynamic(f) { f() }
fun Limited() {
    for true { let _ = [1] }
}
fun Main(){let _ = Grow([])}
`)
	b := findEffect(t, r, "Grow").Resources
	wantUnknownResource(t, b.ListElements)
	wantResource(t, b.DictEntries, 0)
	wantResource(t, b.ExternalCalls, 0)
	d := findEffect(t, r, "Dynamic").Resources
	wantUnknownResource(t, d.ListElements)
	wantUnknownResource(t, d.ExternalCalls)
	if d.OperationsComplete {
		t.Fatal(d)
	}
	l := findEffect(t, r, "Limited").Resources
	wantUnknownResource(t, l.ListElements)
	wantResource(t, l.SetMembers, 0)
	wantResource(t, l.ExternalCalls, 0)
}
func TestResourceInspectionProjectionDeterministic(t *testing.T) {
	file, r := resourceFixture(t, resourcesDuplicate+`fun Main(){Println(Len(Duplicate([1,2])))}
fun UnusedRecursive(n: Int) Int {if n > 0 {return UnusedRecursive(n-1)}; return 0}`)
	entry, c := InspectResourceEffects(file, true)
	if len(c.Diagnostics) != 0 || len(entry.Functions) != 0 || !reflect.DeepEqual(entry.Entry, r.Entry) {
		t.Fatal(c, entry.Entry, r.Entry)
	}
	plain, c := InspectEffects(file)
	if len(c.Diagnostics) != 0 || plain.Entry.Resources != nil {
		t.Fatal(c, plain)
	}
	raw, _ := json.Marshal(r)
	for i := 0; i < 10; i++ {
		actual, _ := InspectResourceEffects(file, false)
		b, _ := json.Marshal(actual)
		if !bytes.Equal(b, raw) {
			t.Fatal("unstable report")
		}
	}
	invalid := source(t, t.TempDir(), "main.nutria", "pkg main\nfun Main(){missing()}")
	bad, c := InspectResourceEffects(invalid, false)
	if len(c.Diagnostics) == 0 || !reflect.DeepEqual(bad, EffectReport{}) {
		t.Fatal(bad, c)
	}
}
func TestResourceInspectionCatalog(t *testing.T) {
	for name := range core {
		if resourceNativeClass("core."+name) == "" {
			t.Error("unclassified", name)
		}
	}
	for _, p := range standardPackages {
		m := p.build()
		for name := range m.native {
			key := m.name + "." + name
			if resourceNativeClass(key) == "" {
				t.Error("unclassified", key)
			}
			if _, ok := resourceExternalNative(key); !ok {
				t.Error("unclassified external", key)
			}
		}
	}
	if resourceNativeClass("list.Future") != "" {
		t.Fatal("new native defaulted known")
	}
}
func TestResourceInspectionBoundLimits(t *testing.T) {
	r := ResourceReason{Code: "limit", Witness: FailureSite{File: "main.nutria", Line: 1, Column: 1}}
	if resConst(maxResourceNumber+1) != nil || resOp("multiply", resConst(maxResourceNumber), resConst(2)) != nil {
		t.Fatal("overflow")
	}
	if b := resUnknown(r).combine("multiply", resKnown(resZero), r); !b.term.zero() {
		t.Fatal(b)
	}
	terms := resLength(0, "xs", "list_elements")
	for i := 0; i < maxResourceTerm; i++ {
		terms = resOp("add", terms, resLength(0, "xs", "list_elements"))
	}
	if terms != nil {
		t.Fatal("expression size cap")
	}
	c := resUnknown(r)
	for i := 0; i < 20; i++ {
		d := r
		d.Witness.Operation = fmt.Sprint(i)
		c = mergeResourceReasons(c, resUnknown(d))
		c = mergeResourceReasons(c, resUnknown(d))
	}
	if !c.truncated || len(c.reasons) != maxResourceReasons || c.report().Kind != "unknown" {
		t.Fatal(c)
	}
	// Unknown operation identity must taint independently known keys, not
	// leave a misleading finite upper bound on that operation.
	u := operationCost("core.Print").combine("add", unknownResources(r), r).report()
	if u.OperationsComplete || len(u.Operations) != 1 {
		t.Fatal(u)
	}
	wantUnknownResource(t, u.Operations[0].Bound)
	ops := zeroResources()
	for i := 0; i < maxResourceOperations+1; i++ {
		ops = ops.combine("add", operationCost(fmt.Sprintf("host.%03d", i)), r)
	}
	report := ops.report()
	if report.OperationsComplete || !report.OperationsTruncated || len(report.Operations) != maxResourceOperations {
		t.Fatal(report)
	}
	wantResource(t, report.ExternalCalls, maxResourceOperations+1)
	for _, op := range report.Operations {
		wantResource(t, op.Bound, 1)
	}
}
func TestResourceInspectionJSONOracle(t *testing.T) {
	path, r := resourceFixture(t, `pkg main
import enc/json
fun Main(){let x = json.Loads("[{\"id\":1},{\"id\":2}]");Println(Len(x),Len(x[0]),Len(x[1]))}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "2 1 1\n" {
		t.Fatal(out.String())
	}
	for _, b := range []ResourceBound{r.Entry.Resources.ListElements, r.Entry.Resources.DictEntries} {
		if b.Upper == nil || *b.Upper < 2 {
			t.Fatal(b)
		}
	}
	wantResource(t, r.Entry.Resources.SetMembers, 0)
}
func TestResourceInspectionBackendOracle(t *testing.T) {
	if !parallelExperimentEnabled {
		t.Skip("list transforms unavailable")
	}
	for _, op := range []string{"Map", "ParallelMap", "Filter", "ParallelFilter"} {
		path, r := resourceFixture(t, `pkg main
import collections/list
fun Transform(n: Int) `+map[bool]string{true: "Bool", false: "Int"}[strings.Contains(op, "Filter")]+` {
    let _ = [n,n]
    return `+map[bool]string{true: "true", false: "n"}[strings.Contains(op, "Filter")]+`
}
fun Main(){Println(Len(list.`+op+`([1,2,3],Transform)))}
`)
		var out bytes.Buffer
		if err := Run(path, &out); err != nil || out.String() != "3\n" {
			t.Fatal(err, out.String())
		}
		wantResource(t, r.Entry.Resources.ListElements, 12)
		wantResource(t, r.Entry.Resources.ExternalCalls, 1)
	}
}

func BenchmarkResourceInspection(b *testing.B) {
	for _, n := range []int{20, 200, 1000} {
		src := "pkg main\nimport collections/list\nfun Main(){ F0() }\n"
		var body strings.Builder
		for i := 0; i < n; i++ {
			fmt.Fprintf(&body, "fun F%d(){let xs = [1,2,3];for x := xs { let _ = [x] };Println(Len(xs))}\n", i)
		}
		path := filepath.Join(b.TempDir(), "main.nutria")
		if err := os.WriteFile(path, []byte(src+body.String()), 0600); err != nil {
			b.Fatal(err)
		}
		modes := []struct {
			name    string
			inspect func(string) (EffectReport, CheckResult)
		}{
			{"effects", InspectEffects}, {"effects_entry", InspectEntryEffects},
			{"resource_full", func(path string) (EffectReport, CheckResult) { return InspectResourceEffects(path, false) }},
			{"resource_entry", func(path string) (EffectReport, CheckResult) { return InspectResourceEffects(path, true) }},
		}
		for _, mode := range modes {
			b.Run(fmt.Sprint(n)+"/"+mode.name, func(b *testing.B) {
				// Measure report bytes separately, not once inside the timed loop.
				report, checked := mode.inspect(path)
				if len(checked.Diagnostics) != 0 {
					b.Fatal(checked.Diagnostics)
				}
				raw, err := json.Marshal(report)
				if err != nil {
					b.Fatal(err)
				}
				b.ReportAllocs()
				b.ResetTimer()
				b.ReportMetric(float64(len(raw)), "report-B")
				for i := 0; i < b.N; i++ {
					_, checked := mode.inspect(path)
					if len(checked.Diagnostics) != 0 {
						b.Fatal(checked.Diagnostics)
					}
				}
			})
		}
	}
}

func TestResourceInspectionSieveAndRecursiveNumeric(t *testing.T) {
	path, r := resourceFixture(t, `pkg main
import collections/list
fun Fib(n: Int) Int {
    if n < 2 {return n}
    return Fib(n-1) + Fib(n-2)
}
fun Main() {
    let flags = []
    for i := 0..<64 {list.Append(flags,true)}
    let count = 0
    for p := 2..<64 {
        if flags[p] {
            count = count + 1
            let j = p+p
            for j < 64 {flags[j] = false; j = j+p}
        }
    }
    Println(count,Fib(10))
}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "18 55\n" {
		t.Fatal(err, out.String())
	}
	wantResource(t, r.Entry.Resources.ListElements, 64)
	wantResource(t, r.Entry.Resources.DictEntries, 0)
	wantResource(t, r.Entry.Resources.SetMembers, 0)
	wantResource(t, r.Entry.Resources.ExternalCalls, 1)
	f := findEffect(t, r, "Fib").Resources
	wantResource(t, f.ListElements, 0)
	wantResource(t, f.ExternalCalls, 0)
}

func TestResourceInspectionOperationBranches(t *testing.T) {
	_, r := resourceFixture(t, `pkg main
fun Branch(b: Bool){
    if b {Print("a");Print("b")} else {Println("a");Println("b");Println("c")}
}
fun Main(){Branch(true)}
`)
	s := r.Entry.Resources
	wantResource(t, s.ExternalCalls, 3)
	if !s.OperationsComplete || len(s.Operations) != 2 || s.Operations[0].Operation != "core.Print" || s.Operations[1].Operation != "core.Println" {
		t.Fatal(s)
	}
	wantResource(t, s.Operations[0].Bound, 2)
	wantResource(t, s.Operations[1].Bound, 3)
}

func TestResourceInspectionParallelLargeOracle(t *testing.T) {
	if !parallelExperimentEnabled {
		t.Skip("transforms unavailable")
	}
	for _, op := range []string{"Map", "ParallelMap"} {
		const n = 256
		path, r := resourceFixture(t, `pkg main
import collections/list
fun Transform(n: Int) Int {let a = [n,n];return Len(a)}
fun Main(){Println(Len(list.`+op+`([`+strings.TrimSuffix(strings.Repeat("1,", n), ",")+`], Transform)))}
`)
		var out bytes.Buffer
		if err := Run(path, &out); err != nil || out.String() != "256\n" {
			t.Fatal(err, out.String())
		}
		wantResource(t, r.Entry.Resources.ListElements, 4*n)
		wantResource(t, r.Entry.Resources.ExternalCalls, 1)
	}
}

func TestResourceInspectionProjectionLimit(t *testing.T) {
	r := ResourceReason{Code: "report_limit", Witness: FailureSite{File: "main.nutria", Line: 1, Column: 1}}
	c := growth(resourceList, resLength(0, "xs", "list_elements"), r).combine("add", operationCost("core.Print"), r)
	p := c.compactProjection(r).report()
	wantUnknownResource(t, p.ListElements)
	wantResource(t, p.DictEntries, 0)
	wantResource(t, p.ExternalCalls, 1)
	if p.OperationsComplete || !p.OperationsTruncated || len(p.Operations) != 0 {
		t.Fatal(p)
	}
}
func TestResourceInspectionParallelReplayOracle(t *testing.T) {
	if !parallelExperimentEnabled || !typedJSONEnabled {
		t.Skip("typed JSON and transforms required")
	}
	const n = 256
	path, r := resourceFixture(t, `pkg main
import (collections/list, enc/json, core/result)
fun Valid(n: Int) Bool {
    let _ = [n,n]
    return result.Ok(json.TryParse("1"))
}
fun Main(){Println(Len(list.ParallelFilter([`+strings.TrimSuffix(strings.Repeat("1,", n), ",")+`],Valid)))}
`)
	var out bytes.Buffer
	if err := Run(path, &out); err != nil || out.String() != "256\n" {
		t.Fatal(err, out.String())
	}
	wantResource(t, r.Entry.Resources.ListElements, 4*n)
	wantResource(t, r.Entry.Resources.DictEntries, 0)
	wantResource(t, r.Entry.Resources.ExternalCalls, 1)
}
