//go:build nutria_experimental_prepared_program

package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nutria-lang/nutriac/token"
)

func TestProgramFailureInspectionHostAndOwnership(t *testing.T) {
	p := replayProgram(t, "review.read")
	d := p.Descriptor()
	var choose *ProgramEntrypoint
	for i := range d.Entrypoints {
		if d.Entrypoints[i].Name == "Choose" {
			choose = &d.Entrypoints[i]
		}
	}
	if choose == nil || choose.Effects.Failures == nil {
		t.Fatal(d)
	}
	f := choose.Effects.Failures
	if f.Recoverable.Complete || f.Fatal.Complete || choose.Effects.Unknown {
		t.Fatal(f)
	}
	denied := findFailure(t, f.Fatal, token.EmbeddedDenied)
	if denied.Origin.Operation != replayKey || len(denied.Calls) == 0 {
		t.Fatal(denied)
	}
	findFailure(t, f.Fatal, token.EmbeddedRuntime)
	noFailure(t, f.Fatal, token.ArgumentCount)
	before, err := json.Marshal(p.Descriptor())
	if err != nil {
		t.Fatal(err)
	}
	f.Fatal.Findings[0].Category = "modified"
	for i := range f.Fatal.Findings {
		if len(f.Fatal.Findings[i].Calls) > 0 {
			f.Fatal.Findings[i].Calls[0].Operation = "modified"
		}
	}
	d.ExecutionConstraints.Categories[0] = "modified"
	after, err := json.Marshal(p.Descriptor())
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("descriptor aliases mutable failure metadata")
	}
	// Missing grants still fail terminally when the actual call is reached.
	run := replayOpts(replayAllow, replayRead).Run
	run.HostGrants = nil
	var diag *token.Diagnostic
	if _, err := p.Run(context.Background(), run); !errors.As(err, &diag) || diag.Code != token.EmbeddedDenied {
		t.Fatal(err)
	}
	checkReplayParity(t, p, replayOpts(replayAllow, replayRead))
}

func TestProgramFailureInspectionMixedNativeChannels(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: `pkg main
import io/text
fun Read() Result { return text.TryLoad("data.txt") }
`, Entrypoints: []string{"Read"}})
	if err != nil {
		t.Fatal(err)
	}
	s := p.Descriptor().Entrypoints[0].Effects.Failures
	if !s.Recoverable.Complete || s.Fatal.Complete {
		t.Fatal(s)
	}
	f := findFailure(t, s.Recoverable, "not_found")
	denial := findFailure(t, s.Fatal, token.EmbeddedDenied)
	if f.Origin != denial.Origin {
		t.Fatal(f, denial)
	}
	sawLimit := false
	for _, f := range s.Fatal.Findings {
		if f.Category == "resource_limit" && f.Origin.Operation == "text.TryLoad" {
			sawLimit = true
		}
	}
	if !sawLimit {
		t.Fatal(s)
	}
	o := ProgramRunOptions{Entry: "Read", ReadFS: fstest.MapFS{}}
	v, err := p.Run(ctx, o)
	r, ok := v.Value.(ProgramResultValue)
	if err != nil || !ok || r.OK || r.Code != "not_found" {
		t.Fatal(v, err)
	}
	o.ReadFS = nil
	var diag *token.Diagnostic
	if _, err = p.Run(ctx, o); !errors.As(err, &diag) || diag.Code != token.EmbeddedDenied {
		t.Fatal(err)
	}
	o.ReadFS = fstest.MapFS{"data.txt": &fstest.MapFile{Data: make([]byte, sourceLimit+1)}}
	if _, err = p.Run(ctx, o); !errors.As(err, &diag) || diag.Code != token.EmbeddedRuntime {
		t.Fatal(err)
	}
}

func TestProgramFailureInspectionRunnerProjection(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: `pkg main
import (io/text, enc/json,datetime,net/http)
fun Read() Result { return text.TryLoad("data") }
fun Strict() Int { let _ = json.Load("data"); return 1 }
fun Create() Result { return text.TryCreate("data","x") }
fun ClockAndNetwork() Int { let _ = datetime.Now(); let _ = http.TryGetJSON("https://example.invalid"); return 1 }
fun Divide() Int { let xs=[1]; let n=0; xs[0]/=n; return 1 }
`, Entrypoints: []string{"Read", "Strict", "Create", "ClockAndNetwork", "Divide"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range p.Descriptor().Entrypoints {
		c := e.Effects.Failures.Fatal
		noFailure(t, c, token.FileReadDenied)
		noFailure(t, c, token.FileCreateDenied)
		noFailure(t, c, token.MissingHTTPFixture)
		switch e.Name {
		case "Read", "Create":
			findFailure(t, c, token.EmbeddedDenied)
		case "Strict":
			findFailure(t, c, token.EmbeddedNotFound)
		case "ClockAndNetwork":
			findFailure(t, c, token.ClockDenied)
			findFailure(t, c, token.NetworkDenied)
		case "Divide":
			findFailure(t, c, token.EmbeddedRuntime)
			noFailure(t, c, token.DivisionByZero)
		}
	}
	for _, tc := range []struct {
		entry, code string
		fs          fstest.MapFS
	}{
		{"Read", token.EmbeddedDenied, nil}, {"Create", token.EmbeddedDenied, nil}, {"Strict", token.EmbeddedNotFound, fstest.MapFS{}}, {"Divide", token.EmbeddedRuntime, nil},
	} {
		var d *token.Diagnostic
		o := ProgramRunOptions{Entry: tc.entry}
		if tc.fs != nil {
			o.ReadFS = tc.fs
		}
		if _, err := p.Run(ctx, o); !errors.As(err, &d) || d.Code != tc.code {
			t.Fatalf("%s: %v", tc.entry, err)
		}
	}
}

// Cross-runner reuse must not cache the mode-projected diagnostics.
func TestProgramFailureInspectionCacheRunnerOrder(t *testing.T) {
	for _, tc := range []struct {
		name, call, code string
		embeddedFirst    bool
	}{
		{"read-then-embedded", `text.TryLoad("missing.txt")`, token.FileReadDenied, false},
		{"embedded-then-create", `text.TryCreate("new.txt","x")`, token.FileCreateDenied, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := "pkg main\nimport io/text\nfun Main(){ let _ = " + tc.call + " }"
			path := source(t, t.TempDir(), "main.nutria", src)
			native := func() *FailureSummary {
				r, c := InspectEffects(path)
				if len(c.Diagnostics) > 0 {
					t.Fatal(c.Diagnostics)
				}
				return r.Entry.Failures
			}
			embedded := func() *FailureSummary {
				p, err := CompileProgram(context.Background(), CompileOptions{Source: src, Entrypoints: []string{"Main"}})
				if err != nil {
					t.Fatal(err)
				}
				return p.Descriptor().Entrypoints[0].Effects.Failures
			}
			var n, e *FailureSummary
			if tc.embeddedFirst {
				e = embedded()
				n = native()
			} else {
				n = native()
				e = embedded()
			}
			findFailure(t, n.Fatal, tc.code)
			noFailure(t, n.Fatal, token.EmbeddedDenied)
			findFailure(t, e.Fatal, token.EmbeddedDenied)
			noFailure(t, e.Fatal, tc.code)
			// Embedded source has a synthetic filename, but no other finding field changes.
			for i := range n.Recoverable.Findings {
				n.Recoverable.Findings[i].Origin.File = "embedded.nutria"
			}
			if !reflect.DeepEqual(n.Recoverable, e.Recoverable) {
				t.Fatal(n.Recoverable, e.Recoverable)
			}
		})
	}
}

func TestProgramFailureInspectionHostResultDiscard(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		discard    bool
	}{
		{"direct", `verify.Read("rev", 1)`, true},
		{"alias", `let f = verify.Read; f("rev", 1)`, true},
		{"binding", `let r = verify.Read("rev", 1); r`, true},
		{"intentional", `let _ = verify.Read("rev", 1)`, false},
		{"reassigned", `let r = verify.Read("rev", 1); r = 1; r`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			p, err := CompileProgram(ctx, CompileOptions{
				Source:      "pkg main\nimport host/verify\nfun Main(){ " + tc.body + " }",
				Entrypoints: []string{"Main"},
				HostModules: []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"String", "Int"}, Result: "String", Effects: []string{"review.read"}}}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			f := p.Descriptor().Entrypoints[0].Effects.Failures
			findFailure(t, f.Fatal, token.EmbeddedDenied)
			if f.Recoverable.Complete {
				t.Fatal("adapter codes must remain unknown", f)
			}
			for _, reply := range []HostResult{{Value: "ok"}, {Code: "not_found"}} {
				o := ProgramRunOptions{Entry: "Main", HostGrants: map[string]HostGrant{replayKey: replayAllow}, HostBindings: map[string]HostCallback{replayKey: func(context.Context, []any) HostResult { return reply }}}
				_, err := p.Run(ctx, o)
				if tc.discard {
					var d *token.Diagnostic
					if !errors.As(err, &d) || d.Code != token.DiscardedResult {
						t.Fatal(err)
					}
					got := findFailure(t, f.Fatal, d.Code)
					if got.Origin.Line != d.At.Line || got.Origin.Column != d.At.Column || got.Origin.Operation != "result_discard" {
						t.Fatal(got, d)
					}
				} else {
					if err != nil {
						t.Fatal(err)
					}
					noFailure(t, f.Fatal, token.DiscardedResult)
				}
			}
		})
	}
}

func TestProgramFailureInspectionCallBoundaries(t *testing.T) {
	for i, tc := range boundaryCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			p, err := CompileProgram(ctx, CompileOptions{Source: strings.ReplaceAll(boundaryFixture, "BODY", tc.body), Entrypoints: []string{"Main"}})
			if err != nil {
				t.Fatal(err)
			}
			_, err = p.Run(ctx, ProgramRunOptions{Entry: "Main"})
			checkBoundaryReport(t, p.Descriptor().Entrypoints[0].Effects, i, true, err)
		})
	}
}

// A registered host adapter rejected for arity never invokes the grant or
// callback; missing binding/grant can still fail before count validation.
func TestProgramFailureInspectionRejectedHostAlias(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{
		Source: `pkg main
import host/verify
fun Main(){ let f=verify.Read; f("rev") }`,
		Entrypoints: []string{"Main"},
		HostModules: []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"String", "Int"}, Result: "String", Effects: []string{"review.read"}}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	f := p.Descriptor().Entrypoints[0].Effects.Failures
	findFailure(t, f.Fatal, token.ArgumentCount)
	findFailure(t, f.Fatal, token.EmbeddedDenied)
	noFailure(t, f.Fatal, token.DiscardedResult)
	if !f.Recoverable.Complete || len(f.Recoverable.Findings) != 0 {
		t.Fatal(f)
	}
	for _, bound := range []bool{true, false} {
		o := ProgramRunOptions{Entry: "Main"}
		want := token.EmbeddedDenied
		if bound {
			o.HostGrants = map[string]HostGrant{replayKey: func(context.Context, []any) bool { t.Fatal("grant invoked"); return true }}
			o.HostBindings = map[string]HostCallback{replayKey: func(context.Context, []any) HostResult { t.Fatal("callback invoked"); return HostResult{} }}
			want = token.ArgumentCount
		}
		var d *token.Diagnostic
		if _, err = p.Run(ctx, o); !errors.As(err, &d) || d.Code != want {
			t.Fatal(err)
		}
	}
}

func TestProgramFailureInspectionNativeArityWitness(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: acceptedThenRejectedNative, Entrypoints: []string{"Main"}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = p.Run(ctx, ProgramRunOptions{Entry: "Main"})
	s := p.Descriptor().Entrypoints[0].Effects
	assertRejectedCallWitness(t, s, err, 6)
	findFailure(t, s.Failures.Recoverable, "valid")
	noFailure(t, s.Failures.Recoverable, "wrong")
}

func TestProgramFailureInspectionHostArityWitness(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{
		Source: `pkg main
import host/verify
fun Main() {
    let f = verify.Read
    let _ = f("rev", 1)
    let _ = f("wrong")
}`,
		Entrypoints: []string{"Main"},
		HostModules: []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"String", "Int"}, Result: "String", Effects: []string{"review.read"}}}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	o := ProgramRunOptions{Entry: "Main", HostGrants: map[string]HostGrant{replayKey: replayAllow}, HostBindings: map[string]HostCallback{replayKey: func(context.Context, []any) HostResult { calls++; return HostResult{Value: "ok"} }}}
	_, err = p.Run(ctx, o)
	if calls != 1 {
		t.Fatalf("callback calls %d", calls)
	}
	assertRejectedCallWitness(t, p.Descriptor().Entrypoints[0].Effects, err, 6)
}
