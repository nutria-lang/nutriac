//go:build nutria_experimental_record_invariants

package compiler

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

const invariantFinding = "record Finding {\n firstLine: Int\n lastLine: Int\n invariant positive: firstLine > 0\n invariant ordered: lastLine >= firstLine\n}\n"

func invariantDiagnostic(t *testing.T, err error, code, text string) *token.Diagnostic {
	t.Helper()
	var d *token.Diagnostic
	if !errors.As(err, &d) || d.Code != code || !strings.Contains(d.Message, text) {
		t.Fatalf("want %s %q, got %v", code, text, err)
	}
	return d
}

func TestRecordInvariantStaticAndRuntime(t *testing.T) {
	for _, tc := range []struct{ expr, name string }{
		{"Finding { firstLine: 1, lastLine: 1 }", ""},
		{"Finding { lastLine: 9, firstLine: 1 }", ""},
		{"Finding { firstLine: 0, lastLine: -1 }", "positive"},
		{"Finding { firstLine: 9, lastLine: 3 }", "ordered"},
		{"Finding { ...Finding { firstLine: 1, lastLine: 3 }, firstLine: 6, lastLine: 9 }", ""},
		{"Finding { ...Finding { firstLine: 1, lastLine: 3 }, firstLine: 6 }", "ordered"},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\n"+invariantFinding+"fun Main() { Println("+tc.expr+") }\n")
			ds := Check(entry, nil).Diagnostics
			var out bytes.Buffer
			err := Run(entry, &out)
			if tc.name == "" {
				if len(ds) != 0 || err != nil || !strings.Contains(out.String(), "Finding") {
					t.Fatalf("check %v, out %q, run %v", ds, out.String(), err)
				}
				return
			}
			if len(ds) != 1 {
				t.Fatalf("check: %v", ds)
			}
			check := invariantDiagnostic(t, ds[0], token.RecordInvariantViolation, "main.Finding."+tc.name)
			run := invariantDiagnostic(t, err, token.RecordInvariantViolation, "main.Finding."+tc.name)
			if check.At != run.At || check.Range != run.Range || !run.Range.Valid() || len(run.Details) != 1 || !strings.Contains(run.Details[0], "declared at") || out.Len() != 0 {
				t.Fatalf("check %+v run %+v output %q", check, run, &out)
			}
		})
	}
}

func TestRecordInvariantExhaustiveDynamic(t *testing.T) {
	// Independent Go oracle: runtime parameters cannot be statically folded.
	src := "pkg main\n" + invariantFinding + "record Proposal {\n finding: Finding\n waived: Bool\n invariant eligible: waived || finding.lastLine > finding.firstLine\n}\nfun Build(a: Int, b: Int, waived: Bool) {\n let f = Finding { firstLine: a, lastLine: b }\n return Proposal { finding: f, waived: waived }\n}\nfun Main(){}\n"
	entry := source(t, t.TempDir(), "main.nutria", src)
	if ds := Check(entry, nil).Diagnostics; len(ds) != 0 {
		t.Fatal(ds)
	}
	m := machine{}
	pkg, _ := m.preparePackage(entry, io.Discard, false)
	fn := pkg.funcs["Build"]
	at := token.Pos{File: entry, Line: 1, Column: 1}
	for a := int64(-1); a <= 2; a++ {
		for b := int64(-1); b <= 2; b++ {
			for _, w := range []bool{false, true} {
				want := ""
				if a <= 0 {
					want = "Finding.positive"
				} else if b < a {
					want = "Finding.ordered"
				} else if !w && b == a {
					want = "Proposal.eligible"
				}
				func() {
					defer func() {
						v := recover()
						if want == "" {
							if v != nil {
								t.Fatalf("%d %d %t: %v", a, b, w, v)
							}
							return
						}
						d, ok := v.(*token.Diagnostic)
						if !ok || d.Code != token.RecordInvariantViolation || !strings.Contains(d.Message, want) {
							t.Fatalf("%d %d %t: want %s, got %v", a, b, w, want, v)
						}
					}()
					m.steps = 0
					got := m.call(fn, at, []any{a, b, w})
					if want == "" {
						r := got.(*recordValue)
						if r.values[0].(*recordValue).values[0] != a || r.values[1] != w {
							t.Fatal(got)
						}
					}
				}()
			}
		}
	}
}

func TestRecordInvariantRejectUnsupportedDeclarations(t *testing.T) {
	for _, tc := range []struct{ name, fields, clauses string }{
		{"duplicate", "x: Int", "invariant good: x > 0\n invariant good: x < 9"},
		{"untyped", "x", "invariant good: x > 0"},
		{"mutable", "xs: List", "invariant good: xs == xs"},
		{"method", "x: Int", "invariant good: Len(x) > 0"},
		{"arithmetic", "x: Int", "invariant good: x + 1 > 0"},
		{"global", "x: Int", "invariant good: other > 0"},
		{"mixed", "x: Int", "invariant good: x > 0.0"},
		{"nonboolean", "x: Int", "invariant good: x"},
		{"boolordered", "x: Bool", "invariant good: x > false"},
		{"differentenum", "a: A, b: B", "invariant good: a == b"},
		{"badmember", "x: Int", "invariant good: x.value == 0"},
		{"badvariant", "a: A", "invariant good: a == A.Missing"},
		{"overflowliteral", "x: Int", "invariant good: x > 9223372036854775808"},
		{"bounded", "x: Int", "invariant good: " + strings.Repeat("true && ", 520) + "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nenum A { Yes }\nenum B { Yes }\nrecord R {\n"+tc.fields+"\n"+tc.clauses+"\n}\nfun Main(){}\n")
			ds := Check(entry, nil).Diagnostics
			if len(ds) == 0 {
				t.Fatal("accepted invalid invariant")
			}
			invariantDiagnostic(t, ds[0], token.InvalidRecordInvariant, "")
			invariantDiagnostic(t, Run(entry, io.Discard), token.InvalidRecordInvariant, "")
		})
	}
}

func TestRecordInvariantExpressionDepthBoundary(t *testing.T) {
	// A left-associated chain of n Boolean operands has n expression levels.
	// Both cases are well within the independent expression-node ceiling.
	for _, levels := range []int{64, 65} {
		t.Run(fmt.Sprint(levels), func(t *testing.T) {
			predicate := strings.Repeat("true && ", levels-1) + "true"
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nrecord R {\n x: Int\n invariant bounded: "+predicate+"\n}\nfun Main(){ Println(R { x: 1 }.x) }\n")
			ds := Check(entry, nil).Diagnostics
			var out bytes.Buffer
			err := Run(entry, &out)
			if levels == 64 {
				if len(ds) != 0 || err != nil || out.String() != "1\n" {
					t.Fatalf("at limit: check %v, run %v, output %q", ds, err, &out)
				}
				return
			}
			if len(ds) != 1 {
				t.Fatalf("above limit: expected one diagnostic, got %v", ds)
			}
			invariantDiagnostic(t, ds[0], token.InvalidRecordInvariant, "nesting limit")
			invariantDiagnostic(t, err, token.InvalidRecordInvariant, "nesting limit")
			if out.Len() != 0 {
				t.Fatalf("above limit: unexpected output %q", &out)
			}
		})
	}
}

func TestRecordInvariantNestedImportedAndAlias(t *testing.T) {
	entry := recordProject(t, map[string]string{
		"types/phase.nutria": "pkg types\nenum Phase { Pending, Failed }\nrecord State { phase: Phase, count: Int }\n",
		"main.nutria":        "pkg main\nimport types as t\nimport collections/list\nrecord Job {\n state: t.State\n tags: List\n invariant eligible: state.phase != t.Phase.Failed || state.count > 0\n}\nfun Main(){\n let tags = [1]\n let j = Job { state: t.State { phase: t.Phase.Failed, count: 1 }, tags: tags }\n list.Append(tags, 2)\n Println(j.state.count, Len(j.tags))\n}\n",
	})
	if ds := Check(entry, nil).Diagnostics; len(ds) != 0 {
		t.Fatal(ds)
	}
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "1 2\n" {
		t.Fatalf("%q %v", &out, err)
	}
	entry = recordProject(t, map[string]string{
		"main.nutria": "pkg main\nrecord R { child: Child, invariant ok: child.grand.count >= 0 }\nfun Main(){ Println(R { child: Child { grand: Grand { count: 2 } } }.child.grand.count) }\n",
		"z.nutria":    "pkg main\nrecord Child { grand: Grand }\nrecord Grand { count: Int }\n",
	})
	if ds := Check(entry, nil).Diagnostics; len(ds) != 0 {
		t.Fatal(ds)
	}
	out.Reset()
	if err := Run(entry, &out); err != nil || out.String() != "2\n" {
		t.Fatalf("%q %v", &out, err)
	}
}

func TestRecordInvariantEnumAndContextualName(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", "pkg main\nenum Phase { Start, Stop }\nrecord Job { phase: Phase, invariant ready: phase == Phase.Start }\nrecord Other { invariant: Int }\nfun invariant(x) { return x }\nfun Main() {\n Println(Other { invariant: invariant(7) }.invariant)\n Println(Job { phase: Phase.Stop })\n}\n")
	ds := Check(entry, nil).Diagnostics
	if len(ds) != 1 {
		t.Fatal(ds)
	}
	invariantDiagnostic(t, ds[0], token.RecordInvariantViolation, "Job.ready")
	var out bytes.Buffer
	invariantDiagnostic(t, Run(entry, &out), token.RecordInvariantViolation, "Job.ready")
	if out.String() != "7\n" {
		t.Fatal(out.String())
	}
}

func TestRecordInvariantEvaluationOrderAndBudget(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", "pkg main\n"+invariantFinding+"fun Value(x: Int) Int { Println(x); return x }\nfun Main() { let f = Finding { firstLine: Value(0), lastLine: Value(9) }; Println(f) }\n")
	var out bytes.Buffer
	invariantDiagnostic(t, Run(entry, &out), token.RecordInvariantViolation, "positive")
	if out.String() != "0\n9\n" {
		t.Fatal(out.String())
	}
	src := "pkg main\nrecord Checked { s: String, t: String, waived: Bool, invariant equal: waived || s == t }\nfun Work(s: String, waived: Bool) { let _ = Checked { s: s, t: s, waived: waived } }\nfun Main(){}\n"
	entry = source(t, t.TempDir(), "main.nutria", src)
	m := machine{}
	pkg, _ := m.preparePackage(entry, io.Discard, false)
	fn := pkg.funcs["Work"]
	at := token.Pos{File: entry, Line: 1, Column: 1}
	steps := func(s string, w bool) int { m.steps = 0; m.call(fn, at, []any{s, w}); return m.steps }
	short, long := steps("a", false), steps(strings.Repeat("a", 4096), false)
	if long-short != 255 {
		t.Fatalf("short %d long %d", short, long)
	}
	if steps("a", true) != steps(strings.Repeat("a", 4096), true) {
		t.Fatal("short circuit performed string comparison")
	}
	m.steps = 0
	m.stepBudgetDelta = long - 1 - DefaultRunSteps
	func() {
		defer func() {
			d, ok := recover().(*token.Diagnostic)
			if !ok || d.Code != token.StepLimit {
				t.Fatalf("expected budget failure, got %v", d)
			}
		}()
		m.call(fn, at, []any{strings.Repeat("a", 4096), false})
	}()
}

func TestRecordInvariantInspection(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", "pkg main\n"+invariantFinding+"fun Make(n: Int) Finding { return Finding { firstLine: n, lastLine: 9 } }\nfun Safe() Finding { return Finding { firstLine: 1, lastLine: 9 } }\nfun Main() { Println(Make(2)) }\n")
	r, c := InspectEffects(entry)
	if len(c.Diagnostics) != 0 {
		t.Fatal(c.Diagnostics)
	}
	f := findFailure(t, r.Entry.Failures.Fatal, token.RecordInvariantViolation)
	if f.Category != "contract" || f.Origin.Operation != "record_invariant" || f.Origin.Line != 8 {
		t.Fatalf("%+v", f)
	}
	for _, f := range findEffect(t, r, "Safe").Failures.Fatal.Findings {
		if f.Code == token.RecordInvariantViolation {
			t.Fatalf("proven-safe literal advertised violation: %+v", f)
		}
	}
}

func TestRecordInvariantREPL(t *testing.T) {
	var out bytes.Buffer
	r, err := NewREPL(t.TempDir(), &out)
	if err != nil {
		t.Fatal(err)
	}
	submit := func(src string) error {
		t.Helper()
		more, err := r.SubmitInteractive(src, "", nil)
		if more {
			t.Fatalf("incomplete %q", src)
		}
		return err
	}
	if err := submit(invariantFinding); err != nil {
		t.Fatal(err)
	}
	if err := submit("let f = Finding { firstLine: 1, lastLine: 3 }"); err != nil {
		t.Fatal(err)
	}
	invariantDiagnostic(t, submit("let f2 = Finding { ...f, firstLine: 9 }"), token.RecordInvariantViolation, "ordered")
	if err := submit("f.lastLine"); err != nil || !strings.HasSuffix(out.String(), "3\n") {
		t.Fatalf("%q %v", &out, err)
	}
}

func BenchmarkRecordInvariantValidation(b *testing.B) {
	for _, mode := range []string{"Manual", "Invariant", "NoValidation"} {
		b.Run(mode, func(b *testing.B) {
			decl := "record Finding { firstLine: Int, lastLine: Int }\n"
			if mode == "Invariant" {
				decl = invariantFinding
			}
			check, imports := "", ""
			if mode == "Manual" {
				imports = "import os/cli\n"
				check = "if start <= 0 { cli.Fail(\"Finding.positive\") }\nif end < start { cli.Fail(\"Finding.ordered\") }\n"
			}
			src := "pkg main\n" + imports + decl + "fun Work(){\n let total = 0\n for i := 1..1000 {\n let start = i\n let end = i + 1\n" + check + "let f = Finding { firstLine: start, lastLine: end }\n total += f.lastLine\n }\n return total\n}\n"
			path := filepath.Join(b.TempDir(), "main.nutria")
			if err := os.WriteFile(path, []byte(src), 0600); err != nil {
				b.Fatal(err)
			}
			m := machine{}
			pkg, _ := m.preparePackage(path, io.Discard, false)
			fn := pkg.funcs["Work"]
			at := token.Pos{File: path, Line: 1, Column: 1}
			if got := m.call(fn, at, nil); got != int64(501500) {
				b.Fatalf("got %v", got)
			}
			steps := m.steps
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				m.steps = 0
				m.call(fn, at, nil)
			}
			b.StopTimer()
			b.ReportMetric(float64(steps), "steps/op")
		})
	}
}

func TestRecordInvariantFiniteDomainCount(t *testing.T) {
	for _, w := range []bool{false, true} {
		for a := int64(-2); a <= 2; a++ {
			for b := int64(-2); b <= 2; b++ {
				expr := fmt.Sprintf("R { a: %d, b: %d, w: %t }", a, b, w)
				src := "pkg main\nrecord R { a: Int, b: Int, w: Bool, invariant ok: w || b >= a }\nfun Main() { let _ = " + expr + " }\n"
				path := source(t, t.TempDir(), "main.nutria", src)
				want := w || b >= a
				if ds := Check(path, nil).Diagnostics; (len(ds) == 0) != want {
					t.Fatalf("%s: %v", expr, ds)
				}
				if err := Run(path, io.Discard); (err == nil) != want {
					t.Fatalf("%s: %v", expr, err)
				}
			}
		}
	}
}

func TestRecordInvariantReviewOrderingAndNumericWork(t *testing.T) {
	// A known false second clause must not preempt an unknown earlier rule.
	src := "pkg main\nrecord R { a: Int, b: Int, invariant first: a > 0, invariant second: b > 0 }\nfun Make(n: Int) Int { let _ = R { a: n, b: 0 }; return 1 }\nfun Main(){ Println(Make(0)) }\n"
	p := source(t, t.TempDir(), "main.nutria", src)
	if ds := Check(p, nil).Diagnostics; len(ds) != 0 {
		t.Errorf("unknown first clause should defer proof: %v", ds)
	}
	invariantDiagnostic(t, Run(p, io.Discard), token.RecordInvariantViolation, "R.first")
	// The same 16KiB numeric literal is referenced repeatedly. A proof can
	// no longer reach the false tail within the bounded work allowance.
	makeSrc := func(number string) string {
		return "pkg main\nrecord R { x: Float, invariant ok: " + strings.Repeat("x == 1.0 && ", 5) + "x < 1.0 }\nfun Main(){ let _ = R { x: " + number + " } }\n"
	}
	p = source(t, t.TempDir(), "main.nutria", makeSrc("1.0"+strings.Repeat("0", 16000)))
	if ds := Check(p, nil).Diagnostics; len(ds) != 0 {
		t.Errorf("numeric proof budget should defer: %v", ds)
	}
	invariantDiagnostic(t, Run(p, io.Discard), token.RecordInvariantViolation, "R.ok")
	p = source(t, t.TempDir(), "main.nutria", makeSrc("1.0"))
	ds := Check(p, nil).Diagnostics
	if len(ds) != 1 {
		t.Fatal(ds)
	}
	invariantDiagnostic(t, ds[0], token.RecordInvariantViolation, "R.ok")
}

const invariantEnumWitnessSource = "pkg main\nenum Phase { Ready, Done }\nrecord Job { phase: Phase, invariant ready: phase == Phase.Ready }\nfun Make(phase: Phase) Int {\n let _ = Job { phase: Phase.Ready }\n let _ = Job { phase: phase }\n return 1\n}\nfun Main(){ Println(Make(Phase.Done)) }\n"

func TestRecordInvariantReviewEnumWitness(t *testing.T) {
	p := source(t, t.TempDir(), "main.nutria", invariantEnumWitnessSource)
	r, c := InspectEffects(p)
	if len(c.Diagnostics) != 0 {
		t.Fatal(c.Diagnostics)
	}
	f := findFailure(t, r.Entry.Failures.Fatal, token.RecordInvariantViolation)
	d := invariantDiagnostic(t, Run(p, io.Discard), token.RecordInvariantViolation, "Job.ready")
	if int(f.Origin.Line) != d.At.Line || f.Origin.Line != 6 {
		t.Fatalf("wrong origin %+v, runtime %+v", f, d)
	}
	// A local variable named like the enum can be an ordinary record field;
	// do not mistake that access for a resolved enum variant.
	p = source(t, t.TempDir(), "main.nutria", "pkg main\nenum Phase { Ready, Done }\nrecord Job { phase: Phase, invariant ready: phase == Phase.Ready }\nrecord Box { Ready: Phase }\nfun Make(Phase: Box) Int { let _ = Job { phase: Phase.Ready }; return 1 }\nfun Main(){ Println(Make(Box{Ready: Phase.Done})) }\n")
	r, c = InspectEffects(p)
	if len(c.Diagnostics) != 0 {
		t.Fatal(c.Diagnostics)
	}
	findFailure(t, r.Entry.Failures.Fatal, token.RecordInvariantViolation)
	invariantDiagnostic(t, Run(p, io.Discard), token.RecordInvariantViolation, "Job.ready")
}

func TestRecordInvariantSpreadWitnessOrder(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"base", "let _ = R {\n ...R { x: n, y: 1 },\n y: 2\n }"},
		{"field", "let _ = R { x: n, y: R { x: n, y: 1 }.y }"},
		{"valid base", "let _ = R { ...R { x: 1, y: 1 }, x: n }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "pkg main\nrecord R { x: Int, y: Int, invariant positive: x > 0 }\nfun Build(n: Int) {\n " + tc.body + "\n}\nfun Main(){ Build(0) }\n"
			p := source(t, t.TempDir(), "main.nutria", src)
			r, c := InspectEffects(p)
			if len(c.Diagnostics) != 0 {
				t.Fatal(c.Diagnostics)
			}
			f := findFailure(t, r.Entry.Failures.Fatal, token.RecordInvariantViolation)
			d := invariantDiagnostic(t, Run(p, io.Discard), token.RecordInvariantViolation, "R.positive")
			if f.Origin.Line != d.At.Line || f.Origin.Column != d.At.Column {
				t.Fatalf("wrong origin %+v, runtime %+v", f, d)
			}
		})
	}
}

func TestRecordInvariantDefinitionReferences(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	const dep = "pkg models\nenum Phase { Ready, Done }\nrecord State { count: Int, phase: Phase }\n"
	const main = "pkg main\nimport models as m\nenum Local { Yes, No }\nrecord Job {\n state: m.State\n local: Local\n invariant positive: state.count > 0\n invariant ready: state.phase == m.Phase.Ready\n invariant yes: local == Local.Yes\n}\nfun Main(){}\n"
	entry := source(t, root, "main.nutria", main)
	models := source(t, root, "models/models.nutria", dep)
	for _, tc := range []struct{ line, name, target, file, body string }{
		{"positive:", "state", "state: m.State", entry, main},
		{"positive:", "count", "record State", models, dep},
		{"ready:", "phase", "record State", models, dep},
		{"ready:", "Phase", "enum Phase", models, dep},
		{"ready:", "Ready", "enum Phase", models, dep},
		{"yes:", "local", "local: Local", entry, main},
		{"yes:", "Local", "enum Local", entry, main},
		{"yes:", "Yes", "enum Local", entry, main},
	} {
		t.Run(tc.line+tc.name, func(t *testing.T) {
			at := occurrence(t, main, tc.line, tc.name)
			want := occurrence(t, tc.body, tc.target, tc.name)
			got := FindDefinition(entry, nil, entry, at)
			span := token.WordSpan(token.Pos{File: tc.file, Line: int(want.Line), Column: int(want.Column)}, tc.name)
			if got == nil || got.File != tc.file || got.Range != span {
				t.Fatalf("definition = %+v, want %s %v", got, tc.file, span)
			}
		})
	}
	// Never navigate through an ambiguous import or to duplicate declarations.
	for _, overlay := range []map[string]string{
		{entry: strings.Replace(main, "import models as m", "import models as m\nimport models as m", 1)},
		{models: dep + "enum Phase { Ready }\n"},
	} {
		body := main
		if text, ok := overlay[entry]; ok {
			body = text
		}
		for _, name := range []string{"Phase", "Ready"} {
			if got := FindDefinition(entry, overlay, entry, occurrence(t, body, "ready:", name)); got != nil {
				t.Fatalf("ambiguous %s resolved: %+v", name, got)
			}
		}
	}
}

// Inspection is conditional on reaching a successful construction boundary.
// A spread base of the exact nominal record type has already been validated.
func TestRecordInvariantUnrelatedSpreadProof(t *testing.T) {
	const src = `pkg main
record State { count: Int }
record R {
 x: Int
 y: Int
 state: State
 invariant positive: x > 0
 invariant nested: state.count > 0
}
fun Change(r: R) R { return R { ...r, y: 2 } }
fun ChangeAny(r) R { return R { ...r, y: 2 } }
fun Keep(r: R) R { return R { ...r, y: 1 } }
fun ChangeX(r: R, n: Int) R { return R { ...r, x: n } }
fun ChangeState(r: R, n: Int) R { return R { ...r, state: State { count: n } } }
fun ChangeKnown(r: R) R { return R { ...r, x: 1 } }
fun Later(r: R, n: Int) R {
 let unchanged = R { ...r, y: 2 }
 return R { ...unchanged, x: n }
}
fun Main() {
 let r = R { x: 1, y: 1, state: State { count: 1 } }
 Println(Change(r).y, ChangeAny(r).y, Keep(r).x, ChangeKnown(r).x)
}
`
	p := source(t, t.TempDir(), "main.nutria", src)
	r, c := InspectEffects(p)
	if len(c.Diagnostics) != 0 {
		t.Fatal(c.Diagnostics)
	}
	for _, name := range []string{"Change", "ChangeAny", "Keep", "ChangeKnown"} {
		for _, f := range findEffect(t, r, name).Failures.Fatal.Findings {
			if f.Code == token.RecordInvariantViolation {
				t.Errorf("%s: spurious invariant failure %+v", name, f)
			}
		}
	}
	findFailure(t, findEffect(t, r, "ChangeAny").Failures.Fatal, token.RecordUpdateBase)
	for _, name := range []string{"ChangeX", "ChangeState"} {
		findFailure(t, findEffect(t, r, name).Failures.Fatal, token.RecordInvariantViolation)
	}
	f := findFailure(t, findEffect(t, r, "Later").Failures.Fatal, token.RecordInvariantViolation)
	if f.Origin.Line != 18 {
		t.Errorf("expected changed spread witness on line 18, got %+v", f)
	}
	var out bytes.Buffer
	if err := Run(p, &out); err != nil || out.String() != "2 2 1 1\n" {
		t.Fatalf("runtime %q %v", &out, err)
	}
	for _, call := range []string{"ChangeX(r, 0)", "ChangeState(r, 0)", "Later(r, 0)"} {
		bad := strings.Replace(src, "Println(Change(r).y, ChangeAny(r).y, Keep(r).x, ChangeKnown(r).x)", "let _ = "+call, 1)
		entry := source(t, t.TempDir(), "main.nutria", bad)
		invariantDiagnostic(t, Run(entry, io.Discard), token.RecordInvariantViolation, "")
	}
}
