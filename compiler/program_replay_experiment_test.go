//go:build nutria_experimental_prepared_program

package compiler

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nutria-lang/nutriac/token"
)

const replayKey = "host/verify.Read"
const replaySource = `pkg main
import host/verify
import datetime
import core/result
fun Lookup(rev: String, line: Int) Result { return verify.Read(rev, line) }
fun Choose(rev: String, line: Int) Result {
    let a = Lookup(rev, line)
    let b = Lookup(rev, line + 1)
    Println(result.Ok(a), result.Ok(b))
    return b
}
fun Direct(active: Bool) Bool {
    if active { datetime.Now() }
    return true
}
fun Mixed(active: Bool) Result {
    let r = Lookup("revision", 12)
    if active { datetime.Now() }
    return r
}
`

func replayProgram(t testing.TB, effect string) *Program {
	t.Helper()
	p, err := CompileProgram(context.Background(), CompileOptions{Source: replaySource,
		Entrypoints: []string{"Choose", "Direct", "Mixed"},
		HostModules: []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"String", "Int"}, Result: "String", Effects: []string{effect}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func replayOpts(grant HostGrant, call HostCallback) RecordOptions {
	return RecordOptions{PolicyIdentity: "synthetic-pr-policy-v1", RecordableAdapters: []string{replayKey},
		Run: ProgramRunOptions{Entry: "Choose", Inputs: []any{"revision", int64(12)},
			HostBindings: map[string]HostCallback{replayKey: call}, HostGrants: map[string]HostGrant{replayKey: grant}}}
}
func replayAllow(context.Context, []any) bool { return true }
func replayRead(_ context.Context, a []any) HostResult {
	return HostResult{Value: fmt.Sprintf("%s:%d", a[0], a[1])}
}
func checkReplayParity(t testing.TB, p *Program, o RecordOptions) ProgramRecording {
	t.Helper()
	var stdout bytes.Buffer
	run := o.Run
	run.Stdout = &stdout
	want, runErr := p.Run(context.Background(), run)
	r, err := p.Record(context.Background(), o)
	if err != nil || r.Receipt == nil || !r.Receipt.Info().Complete {
		t.Fatalf("record: %+v %v", r, err)
	}
	if r.Outcome.Result.Stats != want.Stats || r.Outcome.Stdout != stdout.String() || !replayValueEqual(r.Outcome.Result.Value, want.Value) {
		t.Fatalf("record vs Run: %+v, %+v %q", r.Outcome, want, stdout.String())
	}
	if runErr == nil && r.Outcome.Diagnostic != nil {
		t.Fatal(r.Outcome.Diagnostic)
	}
	if runErr != nil {
		var d *token.Diagnostic
		if !errors.As(runErr, &d) || !reflect.DeepEqual(d, r.Outcome.Diagnostic) {
			t.Fatalf("diagnostic mismatch %v %v", runErr, r.Outcome.Diagnostic)
		}
	}
	got, err := p.Replay(context.Background(), r.Receipt)
	if err != nil || !reflect.DeepEqual(got, r.Outcome) {
		t.Fatalf("replay vs record: %+v %+v %v", got, r.Outcome, err)
	}
	return r
}
func TestProgramReplayOriginAndAuthority(t *testing.T) {
	// A clock adapter label and a native clock may be identical externally.
	p := replayProgram(t, "clock.read")
	var grants, calls atomic.Int64
	o := replayOpts(func(context.Context, []any) bool { grants.Add(1); return true },
		func(ctx context.Context, a []any) HostResult { calls.Add(1); return replayRead(ctx, a) })
	for _, entry := range []string{"Direct", "Mixed"} {
		bad := o
		bad.Run.Entry = entry
		bad.Run.Inputs = []any{false}
		if _, err := p.Record(context.Background(), bad); !errors.Is(err, ErrReplayUnsupported) {
			t.Fatalf("%s: %v", entry, err)
		}
	}
	if grants.Load() != 0 || calls.Load() != 0 {
		t.Fatal("preflight invoked authority")
	}
	r := checkReplayParity(t, p, o)
	if grants.Load() != 4 || calls.Load() != 4 || r.Outcome.Result.Stats.HostCalls != 2 || r.Receipt.Info().Capture.Events != 2 {
		t.Fatalf("counts: %d %d %+v", grants.Load(), calls.Load(), r.Receipt.Info())
	}
	if r.Outcome.Stdout != "true true\n" {
		t.Fatal(r.Outcome.Stdout)
	}
	// No live callbacks, grants or caller inputs are retained by the receipt.
	o.Run.Inputs[0] = "mutated"
	o.Run.HostBindings[replayKey] = func(context.Context, []any) HostResult { panic("replay invoked live callback") }
	o.Run.HostGrants[replayKey] = func(context.Context, []any) bool { panic("replay invoked live grant") }
	out, err := p.Replay(context.Background(), r.Receipt)
	if err != nil || !reflect.DeepEqual(out, r.Outcome) {
		t.Fatal(out, err)
	}
	if calls.Load() != 4 || grants.Load() != 4 {
		t.Fatal("replay invoked live authority")
	}
	bad := o
	bad.RecordableAdapters = nil
	if _, err := p.Record(context.Background(), bad); !errors.Is(err, ErrReplayUnsupported) {
		t.Fatal(err)
	}
	bad = o
	bad.Run.Stdout = &bytes.Buffer{}
	if _, err := p.Record(context.Background(), bad); !errors.Is(err, ErrReplayUnsupported) {
		t.Fatal(err)
	}
	write := replayProgram(t, "review.write")
	if _, err := write.Record(context.Background(), o); !errors.Is(err, ErrReplayUnsupported) {
		t.Fatal(err)
	}
}

// A runtime regression guard is independent of the selected-entry summary.
func TestProgramReplayIndependentGuards(t *testing.T) {
	p := replayProgram(t, "clock.read")
	p.replayEffects["Direct"] = programReplayEffects{} // simulate missing static proof
	r, err := p.Record(context.Background(), RecordOptions{PolicyIdentity: "guard", Run: ProgramRunOptions{Entry: "Direct", Inputs: []any{true}}})
	if err != nil || r.Outcome.Diagnostic == nil || r.Outcome.Diagnostic.Code != token.ClockDenied {
		t.Fatal(r, err)
	}
	p.replayEffects["Choose"] = programReplayEffects{}
	var grants, calls atomic.Int64
	o := replayOpts(func(context.Context, []any) bool { grants.Add(1); return true }, func(context.Context, []any) HostResult { calls.Add(1); return HostResult{Value: "no"} })
	o.RecordableAdapters = nil
	r, err = p.Record(context.Background(), o)
	if !errors.Is(err, ErrReplayUnsupported) || r.Receipt.Info().Complete || calls.Load() != 0 || grants.Load() != 0 {
		t.Fatal(r, err, calls.Load(), grants.Load())
	}
}

func TestProgramReplayDeterministicFailures(t *testing.T) {
	p := replayProgram(t, "review.read")
	for _, tc := range []struct {
		name      string
		grant     HostGrant
		call      HostCallback
		wantCalls int
		fatal     bool
	}{
		{"missing-binding", replayAllow, nil, 0, true},
		{"missing-grant", nil, replayRead, 0, true},
		{"predicate-denied", func(context.Context, []any) bool { return false }, replayRead, 1, true},
		{"grant-panic", func(context.Context, []any) bool { panic("private grant panic") }, replayRead, 1, true},
		{"callback-panic", replayAllow, func(context.Context, []any) HostResult { panic("private callback panic") }, 1, true},
		{"bad-return-kind", replayAllow, func(context.Context, []any) HostResult { return HostResult{Value: int64(7)} }, 1, true},
		{"bad-result", replayAllow, func(context.Context, []any) HostResult { return HostResult{Code: "bad", Value: "unexpected"} }, 1, true},
		{"bad-code", replayAllow, func(context.Context, []any) HostResult { return HostResult{Code: "Bad"} }, 1, true},
		{"oversize-return", replayAllow, func(context.Context, []any) HostResult { return HostResult{Value: strings.Repeat("x", 65537)} }, 1, true},
		{"recoverable-result", replayAllow, func(context.Context, []any) HostResult { return HostResult{Code: "not_found"} }, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := checkReplayParity(t, p, replayOpts(tc.grant, tc.call))
			if r.Outcome.Result.Stats.HostCalls != tc.wantCalls || (r.Outcome.Diagnostic != nil) != tc.fatal {
				t.Fatal(r.Outcome)
			}
			if r.Outcome.Diagnostic != nil && strings.Contains(r.Outcome.Diagnostic.Message, "private") {
				t.Fatal("provider secrets exposed")
			}
		})
	}
	for _, limit := range []int{1, 8, 16, 24, 32, 64} {
		o := replayOpts(replayAllow, replayRead)
		o.Run.MaxSteps = limit
		checkReplayParity(t, p, o)
	}
	o := replayOpts(replayAllow, replayRead)
	o.Run.HostCallLimit = 1
	checkReplayParity(t, p, o)
	o = replayOpts(replayAllow, replayRead)
	o.Run.Inputs[1] = "wrong type"
	checkReplayParity(t, p, o)
}

func TestProgramReplayMismatchAndIsolation(t *testing.T) {
	p := replayProgram(t, "review.read")
	r := checkReplayParity(t, p, replayOpts(replayAllow, replayRead))
	tamper := func(f func(*replayReceiptData)) *ExecutionReceipt {
		copy := *r.Receipt.data
		copy.events = slices.Clone(copy.events)
		f(&copy)
		return &ExecutionReceipt{data: &copy}
	}
	for _, tc := range []struct {
		name   string
		change func(*replayReceiptData)
	}{
		{"program", func(d *replayReceiptData) { d.info.ProgramSHA256 = "different" }},
		{"missing-event", func(d *replayReceiptData) { d.events = d.events[:1] }},
		{"extra-event", func(d *replayReceiptData) { d.events = append(d.events, d.events[1]) }},
		{"swapped-events", func(d *replayReceiptData) { d.events[0], d.events[1] = d.events[1], d.events[0] }},
		{"wrong-argument", func(d *replayReceiptData) {
			d.events[0].args = slices.Clone(d.events[0].args)
			d.events[0].args[1] = int64(13)
		}},
		{"wrong-site", func(d *replayReceiptData) { d.events[0].at.Line++ }},
		{"wrong-phase", func(d *replayReceiptData) { d.events[0].grant = "denied" }},
		{"wrong-response", func(d *replayReceiptData) { d.events[1].value = "changed" }},
		{"wrong-stdout", func(d *replayReceiptData) { d.outcome.Stdout = "wrong" }},
		{"wrong-stats", func(d *replayReceiptData) { d.outcome.Result.Stats.Steps++ }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := p.Replay(context.Background(), tamper(tc.change))
			if !errors.Is(err, ErrReplayMismatch) || !reflect.DeepEqual(got, ReplayOutcome{}) {
				t.Fatalf("unverified output: %+v %v", got, err)
			}
		})
	}
	p2 := replayProgram(t, "other.read")
	if _, err := p2.Replay(context.Background(), r.Receipt); !errors.Is(err, ErrReplayMismatch) {
		t.Fatal(err)
	}
	// Same process, exact identity, independent compile is replay-compatible.
	p3 := replayProgram(t, "review.read")
	if _, err := p3.Replay(context.Background(), r.Receipt); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := p.Replay(context.Background(), r.Receipt)
			if err != nil || !reflect.DeepEqual(got, r.Outcome) {
				t.Errorf("concurrent replay %v %v", got, err)
			}
		}()
	}
	wg.Wait()
}
func TestProgramReplayCancellationAndCaptureLimits(t *testing.T) {
	p := replayProgram(t, "review.read")
	ctx, cancel := context.WithCancel(context.Background())
	var calls, grants atomic.Int64
	o := replayOpts(func(context.Context, []any) bool { grants.Add(1); cancel(); return true },
		func(context.Context, []any) HostResult { calls.Add(1); return HostResult{Value: "no"} })
	r, err := p.Record(ctx, o)
	if !errors.Is(err, context.Canceled) || r.Receipt.Info().Complete || grants.Load() != 1 || calls.Load() != 0 {
		t.Fatal(r, err, grants.Load(), calls.Load())
	}
	if _, err := p.Replay(context.Background(), r.Receipt); !errors.Is(err, ErrReplayIncomplete) {
		t.Fatal(err)
	}
	r, err = p.Record(ctx, o)
	if !errors.Is(err, context.Canceled) || r.Receipt.Info().Complete || grants.Load() != 1 {
		t.Fatal(r, err)
	}
	good := checkReplayParity(t, p, replayOpts(replayAllow, replayRead))
	if got, err := p.Replay(ctx, good.Receipt); !errors.Is(err, context.Canceled) || !reflect.DeepEqual(got, ReplayOutcome{}) {
		t.Fatal(got, err)
	}
	// Argument preflight aborts before any grant; response overflow aborts
	// after the read-only callback, and no partial receipt can be replayed.
	for _, tc := range []struct {
		name      string
		bytes     int
		input     string
		wantCalls int64
	}{
		{"argument", 3000, strings.Repeat("a", 2000), 0},
		{"response", 3000, "short", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c, g atomic.Int64
			o := replayOpts(func(context.Context, []any) bool { g.Add(1); return true }, func(context.Context, []any) HostResult { c.Add(1); return HostResult{Value: strings.Repeat("x", 4096)} })
			o.Run.Inputs[0] = tc.input
			o.CaptureLimits.Bytes = tc.bytes
			r, err := p.Record(context.Background(), o)
			if !errors.Is(err, ErrReplayCaptureLimit) || r.Receipt.Info().Complete || c.Load() != tc.wantCalls || g.Load() != tc.wantCalls {
				t.Fatalf("overflow: %+v %v %d %d", r, err, c.Load(), g.Load())
			}
			if _, err := p.Replay(context.Background(), r.Receipt); !errors.Is(err, ErrReplayIncomplete) {
				t.Fatal(err)
			}
		})
	}
	o = replayOpts(replayAllow, replayRead)
	o.CaptureLimits.Events = 1
	r, err = p.Record(context.Background(), o)
	if !errors.Is(err, ErrReplayCaptureLimit) || r.Receipt.Info().Complete {
		t.Fatal(r, err)
	}
}

func TestProgramReplayMetadataCaptureReservation(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: "pkg main\nfun Main() {}\n"})
	if err != nil {
		t.Fatal(err)
	}
	const entry, policy = "Main", "x"
	metadataBytes := 128 + len(entry) + len(p.descriptor.ProgramSHA256) + len(policy)
	for _, limit := range []int{1, metadataBytes - 1, metadataBytes} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			r, err := p.Record(ctx, RecordOptions{PolicyIdentity: policy, CaptureLimits: ReplayCaptureLimits{Bytes: limit}})
			if !errors.Is(err, ErrReplayCaptureLimit) || r.Receipt == nil || !reflect.DeepEqual(r.Outcome, ReplayOutcome{}) {
				t.Fatalf("capture limit: %+v %v", r, err)
			}
			info := r.Receipt.Info()
			if info.Complete {
				t.Fatal(info)
			}
			if limit < metadataBytes {
				if info.Entry != "" || info.PolicyIdentity != "" || info.Capture != (ReplayCaptureStats{}) {
					t.Fatalf("unreserved metadata retained: %+v", info)
				}
			} else if info.Entry != entry || info.PolicyIdentity != policy || info.Capture != (ReplayCaptureStats{Nodes: 1, Bytes: metadataBytes}) {
				t.Fatalf("metadata exact fit: %+v", info)
			}
			if _, err := p.Replay(ctx, r.Receipt); !errors.Is(err, ErrReplayIncomplete) {
				t.Fatal(err)
			}
		})
	}
}

func TestProgramReplayTypedDetachedValues(t *testing.T) {
	p, err := CompileProgram(context.Background(), CompileOptions{Source: `pkg main
record Data { values: List, attributes: Dict, number: Float }
fun Echo(x: Data) Data { return x }
`, Entrypoints: []string{"Echo"}})
	if err != nil {
		t.Fatal(err)
	}
	v := ProgramRecord{Type: "main.Data", Fields: map[string]any{
		"values":     []any{"original", int64(3)},
		"attributes": ProgramDict{Entries: []ProgramDictEntry{{Key: "z", Value: true}, {Key: "a", Value: false}}},
		"number":     math.Copysign(0, -1),
	}}
	o := RecordOptions{PolicyIdentity: "pure", Run: ProgramRunOptions{Entry: "Echo", Inputs: []any{v}}}
	r := checkReplayParity(t, p, o)
	v.Fields["values"].([]any)[0] = "input mutation"
	result := r.Outcome.Result.Value.(ProgramRecord)
	result.Fields["values"].([]any)[0] = "result mutation"
	got, err := p.Replay(context.Background(), r.Receipt)
	if err != nil {
		t.Fatal(err)
	}
	fields := got.Result.Value.(ProgramRecord).Fields
	if fields["values"].([]any)[0] != "original" || !math.Signbit(fields["number"].(float64)) || fields["attributes"].(ProgramDict).Entries[0].Key != "z" {
		t.Fatal(fields)
	}
	if replayValueEqual(float64(0), math.Copysign(0, -1)) {
		t.Fatal("zero sign lost")
	}
	if replayValueEqual(ProgramDict{Entries: []ProgramDictEntry{{"a", true}, {"z", false}}}, fields["attributes"]) {
		t.Fatal("Dict order lost")
	}
}

func TestProgramReplayConcurrentRecordingAndCallbackOwnership(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: `pkg main
import host/rows
fun Read(x: String) Result { return rows.Read(x) }
`, Entrypoints: []string{"Read"}, HostModules: []ProgramHostModule{{Path: "host/rows", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"String"}, Result: "List<String>", Effects: []string{"rows.read"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	const key = "host/rows.Read"
	ready := make(chan struct{}, 2)
	release := make(chan struct{})
	var wg sync.WaitGroup
	for _, label := range []string{"A", "B"} {
		label := label
		wg.Add(1)
		go func() {
			defer wg.Done()
			payload := []any{label}
			o := RecordOptions{PolicyIdentity: "concurrent", RecordableAdapters: []string{key}, Run: ProgramRunOptions{Entry: "Read", Inputs: []any{label},
				HostBindings: map[string]HostCallback{key: func(_ context.Context, args []any) HostResult {
					if args[0] != label {
						t.Errorf("cross-run input %v", args)
					}
					ready <- struct{}{}
					<-release
					return HostResult{Value: payload}
				}}, HostGrants: map[string]HostGrant{key: replayAllow}}}
			r, err := p.Record(ctx, o)
			if err != nil {
				t.Error(err)
				return
			}
			payload[0] = "provider mutation"
			r.Outcome.Result.Value.(ProgramResultValue).Value.([]any)[0] = "returned mutation"
			got, err := p.Replay(ctx, r.Receipt)
			if err != nil || got.Result.Value.(ProgramResultValue).Value.([]any)[0] != label {
				t.Errorf("detached %v %v", got, err)
			}
		}()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-ready:
		case <-time.After(5 * time.Second):
			close(release)
			wg.Wait()
			t.Fatal("recordings did not overlap")
		}
	}
	close(release)
	wg.Wait()
}

//go:embed testdata/benchmarks/v1/review_policy/main.nutria
var replayPinnedPolicy string

func pinnedReplayCases(t testing.TB) (*Program, []any) {
	t.Helper()
	if fmt.Sprintf("%x", sha256.Sum256([]byte(replayPinnedPolicy))) != reviewPolicyFixtureSHA {
		t.Fatal("pinned review policy changed")
	}
	p, err := CompileProgram(context.Background(), CompileOptions{Source: replayPinnedPolicy, Entrypoints: []string{"CostCases", "Step", "CostBatch"}})
	if err != nil {
		t.Fatal(err)
	}
	r, err := p.Run(context.Background(), ProgramRunOptions{Entry: "CostCases"})
	if err != nil {
		t.Fatal(err)
	}
	rows := r.Value.([]any)
	if len(rows) != reviewPolicyCases {
		t.Fatal("pinned cases", len(rows))
	}
	return p, rows
}
func TestProgramReplayPinnedPolicy(t *testing.T) {
	p, rows := pinnedReplayCases(t)
	for i, raw := range rows {
		row := raw.(ProgramTuple).Items
		o := RecordOptions{PolicyIdentity: "pinned-review-policy-v1", Run: ProgramRunOptions{Entry: "Step", Inputs: row[:2]}}
		r := checkReplayParity(t, p, o)
		got := r.Outcome.Result.Value.(ProgramResultValue)
		if row[2] == true {
			want := ProgramResultValue{OK: true, Value: ProgramTuple{Items: row[4:6]}}
			if !replayValueEqual(got, want) {
				t.Fatalf("independent policy oracle case %d: %v", i, got)
			}
		} else if got.OK || got.Code != row[3] || got.Message != row[3] {
			t.Fatalf("independent rejection oracle case %d: %v", i, got)
		}
	}
}

const replayNestedKey = "host/catalog.Read"
const replayNestedSource = `pkg main
import host/catalog
import os/cli
fun Main(){
    let input = catalog.Box { items: [catalog.Item { labels: [cli.Args()[0]] }] }
    match catalog.Read(input) {
        ok(box) -> Println(box.items[0].labels[0])
        err(code,_) -> Println(code)
    }
    match catalog.Read(input) {
        ok(box) -> Println(box.items[0].labels[0])
        err(code,_) -> Println(code)
    }
}
`

func replayNestedSchema() []ProgramHostModule {
	return []ProgramHostModule{{Path: "host/catalog", Records: []HostRecord{
		{Name: "Item", Fields: []HostField{{Name: "labels", Type: "List<String>"}}},
		{Name: "Box", Fields: []HostField{{Name: "items", Type: "List<Item>"}}},
	}, Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"Box"}, Result: "Box", Effects: []string{"catalog.read"}}}}}
}
func replayNestedLabels(v any) []any {
	return v.(map[string]any)["items"].([]any)[0].(map[string]any)["labels"].([]any)
}

func BenchmarkProgramReplay(b *testing.B) {
	p := replayProgram(b, "review.read")
	o := replayOpts(replayAllow, replayRead)
	b.Run("SyntheticVerifier", func(b *testing.B) { benchmarkReplay(b, p, o) })
	b.Run("NestedAdapter", func(b *testing.B) {
		p, err := CompileProgram(context.Background(), CompileOptions{Source: replayNestedSource, HostModules: replayNestedSchema()})
		if err != nil {
			b.Fatal(err)
		}
		o := RecordOptions{PolicyIdentity: "nested-verifier", RecordableAdapters: []string{replayNestedKey}, Run: ProgramRunOptions{Args: []string{"revision"},
			HostBindings: map[string]HostCallback{replayNestedKey: func(_ context.Context, a []any) HostResult { return HostResult{Value: a[0]} }},
			HostGrants:   map[string]HostGrant{replayNestedKey: replayAllow}, HostCallLimit: 2}}
		benchmarkReplay(b, p, o)
	})

	p, rows := pinnedReplayCases(b)
	b.Run("PinnedReviewStep", func(b *testing.B) {
		row := rows[reviewPolicyRepresentative].(ProgramTuple).Items
		o := RecordOptions{PolicyIdentity: "pinned-review-policy-v1", Run: ProgramRunOptions{Entry: "Step", Inputs: row[:2]}}
		benchmarkReplay(b, p, o)
	})
	b.Run("PinnedReviewPolicy", func(b *testing.B) {
		o := RecordOptions{PolicyIdentity: "pinned-review-policy-v1", Run: ProgramRunOptions{Entry: "CostBatch", Inputs: []any{int64(reviewPolicyTransitions)}}}
		benchmarkReplay(b, p, o)
	})
}
func benchmarkReplay(b *testing.B, p *Program, o RecordOptions) {
	ctx := context.Background()
	var live atomic.Int64
	if len(o.Run.HostBindings) > 0 {
		bindings := make(map[string]HostCallback, len(o.Run.HostBindings))
		for key, call := range o.Run.HostBindings {
			call := call
			if call != nil {
				bindings[key] = func(ctx context.Context, args []any) HostResult {
					live.Add(1)
					return call(ctx, args)
				}
			} else {
				bindings[key] = nil
			}
		}
		o.Run.HostBindings = bindings
	}
	record := checkReplayParity(b, p, o)
	for _, mode := range []string{"Run", "Record", "Replay"} {
		b.Run(mode, func(b *testing.B) {
			live.Store(0)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				switch mode {
				case "Run":
					run := o.Run
					if record.Outcome.Stdout != "" {
						run.Stdout = &bytes.Buffer{}
					}
					_, err := p.Run(ctx, run)
					if err != nil {
						b.Fatal(err)
					}
				case "Record":
					_, err := p.Record(ctx, o)
					if err != nil {
						b.Fatal(err)
					}
				case "Replay":
					_, err := p.Replay(ctx, record.Receipt)
					if err != nil {
						b.Fatal(err)
					}
				}
			}
			b.StopTimer()
			b.ReportMetric(float64(record.Outcome.Result.Stats.Steps), "steps/op")
			b.ReportMetric(float64(record.Outcome.Result.Stats.HostCalls), "billed-host-calls/op")
			actual := live.Load()
			if mode == "Replay" && actual != 0 {
				b.Fatal("replay invoked live callback", actual)
			}
			if mode != "Replay" && actual != int64(b.N)*int64(record.Outcome.Result.Stats.HostCalls) {
				b.Fatal("unexpected synthetic benchmark callback count", actual)
			}
			b.ReportMetric(float64(actual)/float64(b.N), "live-callbacks/op")
			if mode != "Run" {
				b.ReportMetric(float64(record.Receipt.Info().Capture.Bytes), "logical-receipt-B/op")
			}
		})
	}
}

// A wide outer allocation must leave room for its not-yet-copied siblings.
// Without reservations, each nested first child can allocate almost the
// entire remaining budget before the outer list eventually fails.
func TestProgramReplayCaptureReservesAncestorSlots(t *testing.T) {
	outer := []any{[]any{int64(1), int64(2), int64(3), int64(4)}, int64(5), int64(6), int64(7)}
	for _, limits := range []ReplayCaptureLimits{{Nodes: 5, Bytes: 4096}, {Nodes: 128, Bytes: 80}} {
		b, err := newReplayBudget(limits)
		if err != nil {
			t.Fatal(err)
		}
		_, err = b.list(outer, 0)
		if !errors.Is(err, ErrReplayCaptureLimit) || b.stats.Nodes != 1 || b.stats.Bytes != 16 || b.pending != 0 {
			t.Fatalf("nested allocation proceeded despite outstanding siblings: %+v %v", b.stats, err)
		}
	}
}

// The bad second response is not retained or reconstructed; the normal host
// conversion fails at the same call with identical billed stats.
func TestProgramReplayCumulativeHostReturnAndOutputLimits(t *testing.T) {
	p := replayProgram(t, "review.read")
	o := replayOpts(replayAllow, func(context.Context, []any) HostResult { return HostResult{Value: strings.Repeat("x", 40000)} })
	r := checkReplayParity(t, p, o)
	if r.Outcome.Diagnostic == nil || r.Outcome.Result.Stats.HostCalls != 2 || r.Receipt.data.events[1].reply != "bad-value" || r.Receipt.data.events[1].value != nil {
		t.Fatal(r.Outcome, r.Receipt.Info())
	}
	p, err := CompileProgram(context.Background(), CompileOptions{Source: `pkg main
import io/text
fun Main(){ Println(text.Repeat("x", 4096)) }
`})
	if err != nil {
		t.Fatal(err)
	}
	r, err = p.Record(context.Background(), RecordOptions{PolicyIdentity: "output", CaptureLimits: ReplayCaptureLimits{Bytes: 1024}})
	if !errors.Is(err, ErrReplayCaptureLimit) || r.Receipt.Info().Complete || !reflect.DeepEqual(r.Outcome, ReplayOutcome{}) {
		t.Fatal(r, err)
	}
	if _, err := p.Replay(context.Background(), r.Receipt); !errors.Is(err, ErrReplayIncomplete) {
		t.Fatal(err)
	}
}

func TestProgramReplayDivergentOutputIsMismatch(t *testing.T) {
	p, err := CompileProgram(context.Background(), CompileOptions{Source: `pkg main
import host/verify
fun Main(){
	match verify.Read("revision",12){
		ok(v) -> Println(v)
		err(code,_) -> Println(code)
	}
}
`, HostModules: []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Params: []string{"String", "Int"}, Result: "String", Effects: []string{"review.read"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	o := replayOpts(replayAllow, replayRead)
	o.Run.Entry = "Main"
	o.Run.Inputs = nil
	o.CaptureLimits.Bytes = 1024
	r := checkReplayParity(t, p, o)
	bad := *r.Receipt.data
	bad.events = slices.Clone(bad.events)
	bad.events[0].value = strings.Repeat("x", 4096)
	got, err := p.Replay(context.Background(), &ExecutionReceipt{data: &bad})
	if !errors.Is(err, ErrReplayMismatch) || !reflect.DeepEqual(got, ReplayOutcome{}) {
		t.Fatal(got, err)
	}
}

func TestProgramReplayDeterministicCaptureErrors(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields map[string]any
		want   error
	}{
		{"budget-first", map[string]any{"a": strings.Repeat("x", 4096), "z": struct{}{}}, ErrReplayCaptureLimit},
		{"unsupported-first", map[string]any{"a": "value", "b": struct{}{}, "z": strings.Repeat("x", 4096)}, ErrReplayUnsupported},
		{"oversize-field-name", map[string]any{strings.Repeat("k", 4096): struct{}{}, "a": struct{}{}}, ErrReplayCaptureLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first ReplayCaptureStats
			for i := 0; i < 100; i++ {
				b, _ := newReplayBudget(ReplayCaptureLimits{Nodes: 100, Bytes: 1024})
				_, err := b.value(ProgramRecord{Type: "main.X", Fields: tc.fields}, 0)
				if !errors.Is(err, tc.want) || b.pending != 0 {
					t.Fatalf("iteration %d: %v %+v", i, err, b.stats)
				}
				if i == 0 {
					first = b.stats
				} else if first != b.stats {
					t.Fatalf("nondeterministic partial stats: %+v != %+v", first, b.stats)
				}
			}
		})
	}
}

func TestProgramReplayReusesGrantArgsWithoutAliasing(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: replayNestedSource, HostModules: replayNestedSchema()})
	if err != nil {
		t.Fatal(err)
	}
	var calls, grants atomic.Int64
	run := ProgramRunOptions{Args: []string{"A"}, HostCallLimit: 2,
		HostGrants: map[string]HostGrant{replayNestedKey: func(_ context.Context, a []any) bool {
			grants.Add(1)
			if replayNestedLabels(a[0])[0] != "A" {
				t.Error("grant arguments mutated")
			}
			replayNestedLabels(a[0])[0] = "grant edit"
			return true
		}},
		HostBindings: map[string]HostCallback{replayNestedKey: func(_ context.Context, a []any) HostResult {
			calls.Add(1)
			if replayNestedLabels(a[0])[0] != "A" {
				t.Error("grant mutation reached callback")
			}
			replayNestedLabels(a[0])[0] = "callback edit"
			return HostResult{Value: map[string]any{"items": []any{map[string]any{"labels": []any{"A"}}}}}
		}},
	}
	r, err := p.Record(ctx, RecordOptions{Run: run, RecordableAdapters: []string{replayNestedKey}, PolicyIdentity: "isolation"})
	if err != nil || r.Outcome.Stdout != "A\nA\n" {
		t.Fatal(r, err)
	}
	for _, e := range r.Receipt.data.events {
		label := e.args[0].(map[string]any)["items"].([]any)[0].(map[string]any)["labels"].([]any)[0]
		if label != "A" {
			t.Fatal("captured mutated grant/callback argument", label)
		}
	}
	got, err := p.Replay(context.Background(), r.Receipt)
	if err != nil || !reflect.DeepEqual(got, r.Outcome) || calls.Load() != 2 || grants.Load() != 2 {
		t.Fatal(got, err, calls.Load(), grants.Load())
	}
	// A pre-grant failure still stores typed arguments without live calls.
	o := replayOpts(replayAllow, replayRead)
	o.Run.HostCallLimit = 1
	two := checkReplayParity(t, replayProgram(t, "review.read"), o)
	last := two.Receipt.data.events[1]
	if !last.argsValid || last.grant != "" || last.reply != "" || last.args[1] != int64(13) {
		t.Fatal(last)
	}
}

func TestProgramReplaySelectiveDispatch(t *testing.T) {
	ctx := context.Background()
	p, err := CompileProgram(ctx, CompileOptions{Source: `pkg main
import host/verify
import host/unrelated
fun Choose() Result { return verify.Read() }
fun Other() Result { return unrelated.Read() }
fun Pure() Int { return 1 }
`, Entrypoints: []string{"Choose", "Other", "Pure"},
		HostModules: []ProgramHostModule{
			{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Result: "String", Effects: []string{"review.read"}}}},
			{Path: "host/unrelated", Functions: []ProgramHostFunction{{Name: "Read", Result: "String", Effects: []string{"other.read"}}}},
		}})
	if err != nil {
		t.Fatal(err)
	}
	const extra = "host/unrelated.Read"
	allow := []string{replayKey, extra}
	allowed, err := p.replayPreflight("Choose", allow)
	if err != nil || len(allowed) != 1 || !allowed[replayKey] {
		t.Fatal(allowed, err)
	}
	h := (&programReplaySession{allowed: allowed}).bind(p, nil, 0)
	if len(h.modules) != 2 || h.modules["host/unrelated"] != nil || h.modules[replayGuardPath] == nil {
		t.Fatal("unrelated dispatch setup")
	}
	var calls atomic.Int64
	o := RecordOptions{PolicyIdentity: "selected", RecordableAdapters: allow, Run: ProgramRunOptions{Entry: "Choose",
		HostBindings: map[string]HostCallback{replayKey: func(context.Context, []any) HostResult { calls.Add(1); return HostResult{Value: "ok"} }, extra: func(context.Context, []any) HostResult {
			t.Error("unrelated callback")
			return HostResult{Value: "bad"}
		}},
		HostGrants: map[string]HostGrant{replayKey: replayAllow, extra: replayAllow}}}
	r, err := p.Record(ctx, o)
	if err != nil || r.Outcome.Diagnostic != nil || calls.Load() != 1 {
		t.Fatal(r, err, calls.Load())
	}
	if _, err = p.Replay(ctx, r.Receipt); err != nil || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
	o.Run.Entry = "Pure"
	if r, err := p.Record(ctx, o); err != nil || r.Outcome.Result.Value != int64(1) || calls.Load() != 1 {
		t.Fatal(r, err)
	}
	// Corrupt the static summary: the unselected live binding may not survive
	// registry replacement or bypass the common fallback guard.
	p.replayEffects["Choose"] = programReplayEffects{}
	o.Run.Entry = "Choose"
	if r, err := p.Record(ctx, o); !errors.Is(err, ErrReplayUnsupported) || r.Receipt.Info().Complete || calls.Load() != 1 {
		t.Fatal(r, err, calls.Load())
	}
	pure, err := CompileProgram(ctx, CompileOptions{Source: `pkg main
fun Main() {}`})
	if err != nil {
		t.Fatal(err)
	}
	run, err := pure.bindHost(ProgramRunOptions{HostCallLimit: 16})
	if err != nil || run != nil || (&programReplaySession{}).bind(pure, run, 16) != nil {
		t.Fatal("adapter-free run allocated host state", run, err)
	}
}
