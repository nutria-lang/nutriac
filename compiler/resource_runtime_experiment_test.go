//go:build nutria_experimental_prepared_program && nutria_experimental_resource_runtime

package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/nutria-lang/nutriac/token"
)

func runtimeLimit(n uint64) *uint64 { return &n }
func runtimeProgram(t testing.TB, src string, entries ...string) *Program {
	t.Helper()
	p, err := CompileProgram(context.Background(), CompileOptions{Source: src, Entrypoints: entries})
	if err != nil {
		t.Fatal(err)
	}
	return p
}
func requireRuntimeCode(t testing.TB, err error, code string) {
	t.Helper()
	var d *token.Diagnostic
	if !errors.As(err, &d) || d.Code != code {
		t.Fatalf("expected %s, got %v", code, err)
	}
}
func wantRuntimeUsage(t testing.TB, u ResourceUsage, list, dict, set, external uint64) {
	t.Helper()
	if u.ListElements != list || u.DictEntries != dict || u.SetMembers != set || u.ExternalCalls != external {
		t.Fatalf("usage %+v, want %d/%d/%d/%d", u, list, dict, set, external)
	}
}

const runtimeGrowthFixture = `pkg main
import (collections/list, collections/set, os/cli)
fun Main(){
    let xs = [1,2]
    let append = list.Append
    append(xs,3)
    let _ = list.Pop(xs)
    append(xs,4)
    let _ = list.Reverse(xs)
    let _ = list.Slice(xs,0,2)
    let d = {"a":1}
    d["a"] = 2
    d["b"] = 3
    let s = {1,1,2}
    set.Add(s,1)
    set.Add(s,3)
    let other = set.FromList(xs)
    let args = cli.Args()
    let emit = Println
    emit(Len(xs),Len(d),Len(s),Len(other),Len(args))
}
`

func TestResourceRuntimeGrowthAndExactLimits(t *testing.T) {
	p := runtimeProgram(t, runtimeGrowthFixture)
	ctx := context.Background()
	var plain, out bytes.Buffer
	opts := ProgramRunOptions{Args: []string{"one", "two"}, Stdout: &plain}
	old, err := p.Run(ctx, opts)
	if err != nil || plain.String() != "3 2 3 3 2\n" {
		t.Fatal(err, plain.String())
	}
	opts.Stdout = &out
	limits := ResourceLimits{ListElements: runtimeLimit(11), DictEntries: runtimeLimit(2), SetMembers: runtimeLimit(6), ExternalCalls: runtimeLimit(2), Operations: map[string]uint64{"core.Println": 1, "cli.Args": 1}}
	got, err := p.RunWithResources(ctx, opts, limits)
	if err != nil || out.String() != plain.String() || !reflect.DeepEqual(old, got.Result) {
		t.Fatal(err, out.String(), old, got)
	}
	wantRuntimeUsage(t, got.Usage, 11, 2, 6, 2)
	if !reflect.DeepEqual(got.Usage.Operations, []ResourceOperationUsage{{"cli.Args", 1}, {"core.Println", 1}}) {
		t.Fatal(got.Usage)
	}
	for i, name := range runtimeResourceNames {
		t.Run(name, func(t *testing.T) {
			caps := [4]uint64{11, 2, 6, 2}
			caps[i]--
			l := ResourceLimits{ListElements: &caps[0], DictEntries: &caps[1], SetMembers: &caps[2], ExternalCalls: &caps[3]}
			out.Reset()
			r, err := p.RunWithResources(ctx, opts, l)
			requireRuntimeCode(t, err, token.ResourceLimit)
			rej := r.Usage.Rejection
			if rej == nil || rej.Resource != name || rej.Limit != caps[i] || rej.Used+rej.Requested <= rej.Limit || r.Result.Value != nil || out.Len() != 0 {
				t.Fatal(r, out.String())
			}
			used := [4]uint64{r.Usage.ListElements, r.Usage.DictEntries, r.Usage.SetMembers, r.Usage.ExternalCalls}
			for j, u := range used {
				if u > caps[j] {
					t.Fatal(r)
				}
			}
		})
	}
}
func TestResourceRuntimeZeroAndIndependentActualGrowth(t *testing.T) {
	p := runtimeProgram(t, `pkg main
import collections/list
fun Make(n: Int) List {
    let xs = []
    for n > 0 {list.Append(xs,n);n=n-1}
    return xs
}
fun Main(){let _ = []}
`, "Make", "Main")
	ctx := context.Background()
	zero := ResourceLimits{ListElements: runtimeLimit(0), ExternalCalls: runtimeLimit(0)}
	r, err := p.RunWithResources(ctx, ProgramRunOptions{Entry: "Main"}, zero)
	if err != nil {
		t.Fatal(err)
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 0)
	r, err = p.RunWithResources(ctx, ProgramRunOptions{Entry: "Make", Inputs: []any{int64(3)}}, ResourceLimits{ListElements: runtimeLimit(3)})
	if err != nil || !reflect.DeepEqual(r.Result.Value, []any{int64(3), int64(2), int64(1)}) {
		t.Fatal(r, err)
	}
	wantRuntimeUsage(t, r.Usage, 3, 0, 0, 0)
	r, err = p.RunWithResources(ctx, ProgramRunOptions{Entry: "Make", Inputs: []any{int64(3)}}, zero)
	requireRuntimeCode(t, err, token.ResourceLimit)
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 0)
}
func TestResourceRuntimeJSONTextAndCallbacks(t *testing.T) {
	src := `pkg main
import (enc/json, io/text, collections/list)
fun Pair(n: Int) List {return [n,n]}
fun Keep(n: Int) Bool {return n>1}
fun Main(){
    let doc = json.Loads("[{\"a\":[1,2]},{\"b\":3}]")
    let words = text.Words("one two three")
    let split = text.Split("a|b|c","|")
    Println(Len(doc),Len(words),Len(split))
}`
	p := runtimeProgram(t, src)
	var out bytes.Buffer
	r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Stdout: &out}, ResourceLimits{})
	if err != nil || out.String() != "2 3 3\n" {
		t.Fatal(err, out.String())
	}
	wantRuntimeUsage(t, r.Usage, 10, 2, 0, 1)
	// All JSON nested list/dict insertions are charged even on recoverable
	// partial parse failure; an exhausted meter is fatal, not a Result.
	if parallelExperimentEnabled {
		p = runtimeProgram(t, `pkg main
import collections/list
fun Pair(n: Int) List {return [n,n]}
fun Keep(n: Int) Bool {return n>1}
fun Main(){let xs=[1,2,3];let mapped=list.Map(xs,Pair);let filtered=list.Filter(xs,Keep);Println(Len(mapped),Len(filtered))}`)
		out.Reset()
		r, err = p.RunWithResources(context.Background(), ProgramRunOptions{Stdout: &out}, ResourceLimits{ListElements: runtimeLimit(14)})
		if err != nil || out.String() != "3 2\n" {
			t.Fatal(r, err, out.String())
		}
		wantRuntimeUsage(t, r.Usage, 14, 0, 0, 1)
		r, err = p.RunWithResources(context.Background(), ProgramRunOptions{}, ResourceLimits{ListElements: runtimeLimit(13)})
		requireRuntimeCode(t, err, token.ResourceLimit)
		if r.Usage.ListElements != 12 || r.Usage.Rejection.Requested != 2 {
			t.Fatal(r)
		}
	}
}
func TestResourceRuntimeHostAdmission(t *testing.T) {
	ctx := context.Background()
	src := `pkg main
import (host/verify, core/result)
fun Read() List {let call=verify.Read; return result.Value(call())}
fun Input(xs: List) List {return xs}
`
	schema := []ProgramHostModule{{Path: "host/verify", Functions: []ProgramHostFunction{{Name: "Read", Result: "List<List<Int>>", Effects: []string{"review.read"}}}}}
	p, err := CompileProgram(ctx, CompileOptions{Source: src, HostModules: schema, Entrypoints: []string{"Read", "Input"}})
	if err != nil {
		t.Fatal(err)
	}
	key := "host/verify.Read"
	for _, tc := range []struct {
		name            string
		limits          ResourceLimits
		allow           bool
		call, grant     int
		growth, attempt uint64
		code            string
	}{
		{"exact", ResourceLimits{ListElements: runtimeLimit(5), ExternalCalls: runtimeLimit(1)}, true, 1, 1, 5, 1, ""},
		{"response too large", ResourceLimits{ListElements: runtimeLimit(4)}, true, 1, 1, 0, 1, token.ResourceLimit},
		{"zero external", ResourceLimits{ExternalCalls: runtimeLimit(0)}, true, 0, 0, 0, 0, token.ResourceLimit},
		{"zero operation", ResourceLimits{ExternalCalls: runtimeLimit(1), Operations: map[string]uint64{key: 0}}, true, 0, 0, 0, 0, token.ResourceLimit},
		{"denied grant", ResourceLimits{}, false, 0, 1, 0, 1, token.EmbeddedDenied},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls, grants := 0, 0
			o := ProgramRunOptions{Entry: "Read", HostBindings: map[string]HostCallback{key: func(context.Context, []any) HostResult {
				calls++
				return HostResult{Value: []any{[]any{int64(1), int64(2)}, []any{int64(3)}}}
			}}, HostGrants: map[string]HostGrant{key: func(context.Context, []any) bool { grants++; return tc.allow }}}
			r, err := p.RunWithResources(ctx, o, tc.limits)
			if tc.code != "" {
				requireRuntimeCode(t, err, tc.code)
				if r.Result.Value != nil {
					t.Fatal(r)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if calls != tc.call || grants != tc.grant {
				t.Fatal(calls, grants, r, err)
			}
			wantRuntimeUsage(t, r.Usage, tc.growth, 0, 0, tc.attempt)
		})
	}
	// Input conversion and outbound copy are not guest growth.
	in := []any{[]any{int64(1), int64(2)}, []any{int64(3)}}
	r, err := p.RunWithResources(ctx, ProgramRunOptions{Entry: "Input", Inputs: []any{in}}, ResourceLimits{ListElements: runtimeLimit(0)})
	if err != nil || !reflect.DeepEqual(r.Result.Value, in) {
		t.Fatal(r, err)
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 0)
	r, err = p.RunWithResources(ctx, ProgramRunOptions{Entry: "Read"}, ResourceLimits{})
	requireRuntimeCode(t, err, token.EmbeddedDenied)
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 1)
}
func TestResourceRuntimeUnsupportedAndOrdinaryParity(t *testing.T) {
	p := runtimeProgram(t, `pkg main
import regex
fun Main(){let p=regex.Compile("x");let _=regex.FindFirst(p,"x")}
fun Safe() Int{return 1}
`, "Main", "Safe")
	ctx := context.Background()
	if _, err := p.Run(ctx, ProgramRunOptions{}); err != nil {
		t.Fatal(err)
	}
	r, err := p.RunWithResources(ctx, ProgramRunOptions{}, ResourceLimits{})
	requireRuntimeCode(t, err, token.ResourceUnsupported)
	if r.Usage.Rejection == nil || r.Usage.Rejection.Operation != "regex.FindFirst" {
		t.Fatal(r)
	}
	r, err = p.RunWithResources(ctx, ProgramRunOptions{Entry: "Safe"}, ResourceLimits{})
	if err != nil || r.Result.Value != int64(1) {
		t.Fatal(r, err)
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 0)
}
func TestResourceRuntimeInventoryAndConfig(t *testing.T) {
	for name, s := range runtimeNativeRegistry() {
		if s.class == "" {
			t.Errorf("unclassified installed native %s", name)
		}
	}
	p := runtimeProgram(t, "pkg main\nfun Main() {}")
	for _, l := range []ResourceLimits{{ListElements: runtimeLimit(MaxResourceCounter + 1)}, {Operations: map[string]uint64{"core.Len": 1}}, {Operations: map[string]uint64{"unknown.Operation": 0}}, {Operations: map[string]uint64{"host/absent.Run": 0}}} {
		_, err := p.RunWithResources(context.Background(), ProgramRunOptions{}, l)
		requireRuntimeCode(t, err, token.InvalidEmbedConfig)
	}
	// Exercise the guard on a genuinely unclassified native dispatch,
	// independent of any particular registry entry.
	r, _ := newRuntimeResourceMeter(p, ResourceLimits{})
	m := machine{}
	m.setResourceMeter(r)
	called := false
	fn := m.resourceNativeValue("missing.Unclassified", func(*machine, token.Pos, []any) any { called = true; return nil })
	var err error
	func() { defer m.captureDiagnostic(&err); fn(&m, token.Pos{}, nil) }()
	requireRuntimeCode(t, err, token.ResourceUnsupported)
	if called {
		t.Fatal("unclassified native executed")
	}
}
func TestResourceRuntimeConcurrentFreshUsage(t *testing.T) {
	p := runtimeProgram(t, `pkg main
fun Echo(xs: List) List {return [xs,xs]}`, "Echo")
	var wg sync.WaitGroup
	errs := make(chan error, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Entry: "Echo", Inputs: []any{[]any{int64(1)}}}, ResourceLimits{ListElements: runtimeLimit(2)})
			if err != nil || r.Usage.ListElements != 2 {
				errs <- fmt.Errorf("usage %+v: %v", r, err)
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
func TestResourceRuntimeJSONStatsAndOverflow(t *testing.T) {
	p := runtimeProgram(t, "pkg main\nfun Main() {}")
	r, _ := newRuntimeResourceMeter(p, ResourceLimits{})
	r.used[0] = MaxResourceCounter
	m := machine{}
	m.setResourceMeter(r)
	var err error
	func() { defer m.captureDiagnostic(&err); m.resourceGrowth(token.Pos{}, 0, 1) }()
	requireRuntimeCode(t, err, token.ResourceLimit)
	u := r.usage()
	if u.ListElements != MaxResourceCounter {
		t.Fatal(u)
	}
	raw, err := json.Marshal(u)
	if err != nil || !strings.Contains(string(raw), "9007199254740991") {
		t.Fatal(string(raw), err)
	}
}

type runtimeCountingFS struct {
	opens    int
	delegate fs.FS
}

func (f *runtimeCountingFS) Open(name string) (fs.File, error) {
	f.opens++
	return f.delegate.Open(name)
}

type runtimeCountingCreate struct{ calls int }

func (f *runtimeCountingCreate) CreateFile(context.Context, string, string) error {
	f.calls++
	return nil
}

func TestResourceRuntimeNativeIOAdmission(t *testing.T) {
	ctx := context.Background()
	p := runtimeProgram(t, `pkg main
import (io/text,core/result)
fun Main(){let load=text.TryLoad;let r=load("missing.txt");Println(result.Code(r))}
`)
	read := &runtimeCountingFS{delegate: fstest.MapFS{}}
	var out bytes.Buffer
	opts := ProgramRunOptions{ReadFS: read, Stdout: &out}
	r, err := p.RunWithResources(ctx, opts, ResourceLimits{Operations: map[string]uint64{"text.TryLoad": 0}})
	requireRuntimeCode(t, err, token.ResourceLimit)
	if read.opens != 0 || out.Len() != 0 {
		t.Fatal(read.opens, out.String())
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 0)
	r, err = p.RunWithResources(ctx, opts, ResourceLimits{ExternalCalls: runtimeLimit(2)})
	if err != nil || read.opens != 1 || out.String() != "not_found\n" {
		t.Fatal(r, err, read.opens, out.String())
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 2)
	r, err = p.RunWithResources(ctx, ProgramRunOptions{}, ResourceLimits{})
	requireRuntimeCode(t, err, token.EmbeddedDenied)
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 1)

	p = runtimeProgram(t, `pkg main
import io/text
fun Main(){let _ = text.TryCreate("new.txt","payload")}
`)
	create := &runtimeCountingCreate{}
	r, err = p.RunWithResources(ctx, ProgramRunOptions{CreateFS: create}, ResourceLimits{ExternalCalls: runtimeLimit(0)})
	requireRuntimeCode(t, err, token.ResourceLimit)
	if create.calls != 0 {
		t.Fatal(create.calls)
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 0)
	r, err = p.RunWithResources(ctx, ProgramRunOptions{CreateFS: create}, ResourceLimits{ExternalCalls: runtimeLimit(1)})
	if err != nil || create.calls != 1 {
		t.Fatal(r, err, create.calls)
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 1)
}

func TestResourceRuntimeStreamAndRecoverableJSONGrowth(t *testing.T) {
	p := runtimeProgram(t, `pkg main
import (io/text,enc/json,core/result)
fun Main(){
    let counts = text.WordCounts(text.Lines("words.txt"))
    let bad = json.TryLoad("bad.json")
    Println(Len(counts), result.Code(bad))
}
`)
	read := fstest.MapFS{"words.txt": &fstest.MapFile{Data: []byte("one two one\n")}, "bad.json": &fstest.MapFile{Data: []byte("[1,2,]")}}
	var out bytes.Buffer
	opts := ProgramRunOptions{ReadFS: read, Stdout: &out}
	r, err := p.RunWithResources(context.Background(), opts, ResourceLimits{})
	if err != nil || out.String() != "2 invalid_json\n" {
		t.Fatal(r, err, out.String())
	}
	wantRuntimeUsage(t, r.Usage, 2, 2, 0, 4)
	// Do not turn a metering diagnostic into a recoverable JSON failure.
	out.Reset()
	r, err = p.RunWithResources(context.Background(), opts, ResourceLimits{ListElements: runtimeLimit(1)})
	requireRuntimeCode(t, err, token.ResourceLimit)
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
	wantRuntimeUsage(t, r.Usage, 1, 2, 0, 3)
}
func TestResourceRuntimeHostMalformedResponse(t *testing.T) {
	key := "host/probe.Get"
	p, err := CompileProgram(context.Background(), CompileOptions{Source: `pkg main
import host/probe
fun Main(){let _=probe.Get()}`, HostModules: []ProgramHostModule{{Path: "host/probe", Functions: []ProgramHostFunction{{Name: "Get", Result: "List<Int>", Effects: []string{"review.read"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	o := ProgramRunOptions{HostBindings: map[string]HostCallback{key: func(context.Context, []any) HostResult { return HostResult{Value: []any{int64(1), "invalid"}} }}, HostGrants: map[string]HostGrant{key: func(context.Context, []any) bool { return true }}}
	r, err := p.RunWithResources(context.Background(), o, ResourceLimits{ListElements: runtimeLimit(0)})
	requireRuntimeCode(t, err, token.EmbeddedRuntime)
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 1)
}
func TestResourceRuntimeOperationAndAggregateAreAtomic(t *testing.T) {
	p := runtimeProgram(t, `pkg main
fun Main(){let emit=Println;emit(1);emit(2)}
`)
	var out bytes.Buffer
	r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Stdout: &out}, ResourceLimits{ExternalCalls: runtimeLimit(2), Operations: map[string]uint64{"core.Println": 1}})
	requireRuntimeCode(t, err, token.ResourceLimit)
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 1)
	if out.String() != "1\n" || r.Usage.Rejection.Resource != "operation_attempts" || r.Usage.Operations[0].Attempts != 1 {
		t.Fatal(r, out.String())
	}
}

func TestResourceRuntimeCancellationAfterAdmittedHostCall(t *testing.T) {
	key := "host/probe.Read"
	p, err := CompileProgram(context.Background(), CompileOptions{Source: `pkg main
import host/probe
fun Main(){let _=probe.Read()}`, HostModules: []ProgramHostModule{{Path: "host/probe", Functions: []ProgramHostFunction{{Name: "Read", Result: "List<Int>", Effects: []string{"review.read"}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	o := ProgramRunOptions{HostBindings: map[string]HostCallback{key: func(context.Context, []any) HostResult { cancel(); return HostResult{Value: []any{int64(1)}} }}, HostGrants: map[string]HostGrant{key: func(context.Context, []any) bool { return true }}}
	r, err := p.RunWithResources(ctx, o, ResourceLimits{})
	if !errors.Is(err, context.Canceled) || r.Result.Value != nil {
		t.Fatal(r, err)
	}
	wantRuntimeUsage(t, r.Usage, 0, 0, 0, 1)
}
func TestResourceRuntimeNestedLiteralAndStoredAlias(t *testing.T) {
	p := runtimeProgram(t, `pkg main
fun Main(){let calls=[Println];let _=[{"k":[1,2]},[3]];calls[0](1)}
`)
	var out bytes.Buffer
	r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Stdout: &out}, ResourceLimits{ListElements: runtimeLimit(6), DictEntries: runtimeLimit(1), ExternalCalls: runtimeLimit(1)})
	if err != nil || out.String() != "1\n" {
		t.Fatal(r, err, out.String())
	}
	wantRuntimeUsage(t, r.Usage, 6, 1, 0, 1)
	out.Reset()
	r, err = p.RunWithResources(context.Background(), ProgramRunOptions{Stdout: &out}, ResourceLimits{ListElements: runtimeLimit(6), ExternalCalls: runtimeLimit(0)})
	requireRuntimeCode(t, err, token.ResourceLimit)
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
	wantRuntimeUsage(t, r.Usage, 6, 1, 0, 0)
}

func TestResourceRuntimeSieveRecursiveAndPolicy(t *testing.T) {
	p := runtimeProgram(t, `pkg main
import collections/list
fun Fib(n: Int) Int {if n<2 {return n};return Fib(n-1)+Fib(n-2)}
fun Main(){
    let flags=[]
    for i:=0..<64 {list.Append(flags,true)}
    let count=0
    for p:=2..<64 {
        if flags[p] {
            count=count+1
            let j=p+p
            for j<64 {flags[j]=false;j=j+p}
        }
    }
    Println(count,Fib(10))
}`)
	var out bytes.Buffer
	r, err := p.RunWithResources(context.Background(), ProgramRunOptions{Stdout: &out}, ResourceLimits{ListElements: runtimeLimit(64), ExternalCalls: runtimeLimit(1)})
	if err != nil || out.String() != "18 55\n" {
		t.Fatal(r, err, out.String())
	}
	wantRuntimeUsage(t, r.Usage, 64, 0, 0, 1)
	out.Reset()
	r, err = p.RunWithResources(context.Background(), ProgramRunOptions{Stdout: &out}, ResourceLimits{ListElements: runtimeLimit(63)})
	requireRuntimeCode(t, err, token.ResourceLimit)
	if out.Len() != 0 {
		t.Fatal(out.String())
	}
	wantRuntimeUsage(t, r.Usage, 63, 0, 0, 0)
	p = runtimeProgram(t, resourceRuntimePolicySource, "CostBatch")
	opts := ProgramRunOptions{Entry: "CostBatch", Inputs: []any{int64(64)}}
	ref, err := p.Run(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	r, err = p.RunWithResources(context.Background(), opts, ResourceLimits{ListElements: runtimeLimit(19), ExternalCalls: runtimeLimit(0)})
	if err != nil || !reflect.DeepEqual(r.Result, ref) {
		t.Fatal(r, ref, err)
	}
	wantRuntimeUsage(t, r.Usage, 19, 0, 0, 0)
}
