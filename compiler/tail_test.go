//go:build nutria_experimental_tail

package compiler

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/ast"
)

type tailResult struct {
	text  string
	steps int
	err   error
}

// Use in-memory source so this exercises the same binder on native and WASM.
func runTailTest(t *testing.T, src string, limit int, vm, disable bool) (r tailResult) {
	t.Helper()
	file, err := Parse("tail.nutria", "pkg main\n"+src+"\n")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	m := machine{out: &out, stepBudgetDelta: limit - DefaultRunSteps}
	if vm {
		m.enableBytecode(true)
	}
	defer func() {
		r.text = out.String()
		r.steps = m.steps
		if m.calls != 0 || m.nesting != 0 {
			t.Fatal("leaked depth")
		}
	}()
	defer m.captureDiagnostic(&r.err)
	pkg := &module{name: "main", funcs: make(map[string]*function)}
	m.linkPackage(pkg, []*ast.Program{file}, "")
	if disable { // retain existing builtin caches and remove only self edges
		for e, v := range m.knownCalls {
			if _, ok := v.(*function); ok {
				delete(m.knownCalls, e)
			}
		}
	}
	entry := pkg.funcs["Main"]
	m.call(entry, entry.decl.Name.At, nil)
	return
}

func TestTailBehavior(t *testing.T) {
	const depth = "call depth limit exceeded"
	cases := []struct{ name, src, out, msg string }{
		{"denied", `import datetime
 fun F(n){if n==0 {ret datetime.Now()}; ret F(n-1)}
 fun Main(){F(300)}`, "", "wall-clock access is unavailable"},
		{"atLimit", `fun F(n){if n==0 {ret 7};ret F(n-1)}
 fun G(n){if n==0 {ret F(300)}; ret 0+G(n-1)}
 fun Main(){Println(G(125))}`, "7\n", ""},
		{"argumentAtLimit", `fun Id(x){ret x}
 fun F(n){if n==0 {ret 7};ret F(Id(n-1))}
 fun G(n){if n==0 {ret F(300)}; ret 0+G(n-1)}
 fun Main(){Println(G(125))}`, "", depth},
		{"twoSites", `fun F(a,n){if n==0 {ret a};if a==1 {ret F(2,n-1)};ret F(1,n-1)}
 fun Main(){Println(F(1,301))}`, "2\n", ""},
		{"repeat", `fun F(a,b,n){if n==0 {ret a+b};ret F(b,b,n-1)}
 fun Main(){Println(F(1,2,301))}`, "4\n", ""},
		{"sum", `fun S(a,n) { if n>10000 { return a }; return S(a+n*n,n+1) }
 fun Main() { Println(S(0,1)) }`, "333383335000\n", ""},
		{"swap", `fun F(a,b,n: Int) Int { let old=a; if n>0 { ret F(b,old,n-1) }; ret 10*a+b }
 fun Main(){Println(F(1,2,1001))}`, "21\n", ""},
		{"wide", `fun F(a,b,c,d,n) { if n==0 {ret a}; ret F(d,a,b,c,n-1) }
 fun Main(){Println(F(1,2,3,4,1001))}`, "4\n", ""},
		{"match", `fun F(x,n) { match x { case true {if n==0 {ret 1}; ret F(false,n-1)} else {let y=n-1; if n==0 {ret 2}; ret F(true,y)} } }
 fun Main(){Println(F(true,1001))}`, "2\n", ""},
		{"shadow", `fun Other(n) {ret 42}
 fun F(n) {let F=Other; ret F(n)}
 fun Main(){Println(F(1))}`, "42\n", ""},
		{"alias", `fun F(n){let g=F;ret g(n)}
 fun Main(){F(0)}`, "", depth},
		{"shadowSelf", `fun F(n){let F=F;ret F(n)}
 fun Main(){F(0)}`, "", depth},
		{"mutual", `fun A(){ret B()}
 fun B(){ret A()}
 fun Main(){A()}`, "", depth},
		{"method", `rec R { x }
 fun R::F(self){ret self.F()}
 fun Main(){R {x:1}.F()}`, "", depth},
		{"loop", `fun F(){for true {ret F()}}
 fun Main(){F()}`, "", depth},
		{"nonTail", `fun F(n){ret 1+F(n+1)}
 fun Main(){F(0)}`, "", depth},
		{"zero", `fun F(){ret F()}
 fun Main(){F()}`, "", "step limit exceeded"},
		{"closure", `fun F(n){if n==0 {ret fun(){ret 1}}; ret F(n-1)}
 fun Main(){F(300)}`, "", "cannot return a closure"},
		{"param", `fun F(n: Int){if n==0 {ret F("bad")}; ret F(n-1)}
 fun Main(){F(300)}`, "", "parameter n expects Int"},
		{"result", `fun F(n) Int {if n==0 {return "bad"}; return F(n-1)}
 fun Main(){F(300)}`, "", "return contract expects Int"},
		{"fallthrough", `fun F(n) Int {if n>0 {return F(n-1)}}
 fun Main(){F(300)}`, "", "no value returned"},
		{"overflow", `fun F(n){if n==0 {ret F(n+9223372036854775807+1)};ret F(n-1)}
 fun Main(){F(300)}`, "", "overflow"},
		{"arity", `fun F(n){ret F(n,n)}
 fun Main(){F(0)}`, "", "expects 1 arguments"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			limit := 200000
			if c.name == "zero" {
				limit = 4097
			}
			a := runTailTest(t, c.src, limit, false, false)
			if a.text != c.out || (c.msg == "") != (a.err == nil) || a.err != nil && !strings.Contains(a.err.Error(), c.msg) {
				t.Fatalf("output %q error %v", a.text, a.err)
			}
			if c.name == "zero" && a.steps != limit {
				t.Fatalf("steps %d", a.steps)
			}
			if ExperimentalVMAvailable {
				b := runTailTest(t, c.src, limit, true, false)
				if !reflect.DeepEqual(a, b) {
					t.Fatalf("tree %+v VM %+v", a, b)
				}
			}
		})
	}
	if (runtime.GOOS == "js" || runtime.GOOS == "wasip1") && ExperimentalVMAvailable {
		t.Fatal("unexpected native VM on WASM")
	}
}

func TestTailMeter(t *testing.T) {
	for _, src := range []string{
		`fun Log(x){Println(x);ret x}
 fun F(x,y,n: Int) Int {if n==0 {ret x}; ret F(Log(y),Log(x),n-1)}
 fun Main(){Println(F(1,2,3))}`,
		`fun F(n: Int) Int{if n==0 {return F("bad")}; return F(n-1)}
 fun Main(){F(3)}`,
		`fun F(n) Int {if n==0 {return "bad"}; return F(n-1)}
 fun Main(){F(3)}`,
		`fun F(n){if n==0 {ret F(1/0)}; ret F(n-1)}
 fun Main(){F(3)}`,
		`fun F(n){match n {case 0 {ret 1} else {ret F(n-1)}}}
 fun Main(){Println(F(3))}`,
	} {
		full := runTailTest(t, src, 1000, false, true)
		if strings.Contains(src, "Log") && full.text != "2\n1\n1\n2\n2\n1\n2\n" {
			t.Fatalf("order %q", full.text)
		}
		for i := 1; i <= full.steps+1; i++ {
			want := runTailTest(t, src, i, false, true)
			for _, vm := range []bool{false, true} {
				if vm && !ExperimentalVMAvailable {
					continue
				}
				got := runTailTest(t, src, i, vm, false)
				if !reflect.DeepEqual(want, got) {
					t.Fatalf("limit %d VM %t expected %+v got %+v", i, vm, want, got)
				}
			}
		}
	}
}

type tailCancelWriter struct{ cancel context.CancelFunc }

func (w tailCancelWriter) Write(p []byte) (int, error) { w.cancel(); return len(p), nil }
func TestTailCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := RunEmbedded(ctx, EmbeddedOptions{Source: `pkg main
 fun F(n){if n==500 {Println(n)};return F(n+1)}
 fun Main(){F(0)}`, Stdout: tailCancelWriter{cancel}})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
