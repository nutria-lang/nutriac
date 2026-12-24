//go:build nutria_experimental_tail && nutria_experimental_vm && !js && !wasip1

package compiler

import (
	"bytes"
	"testing"
)

func TestTailVMExecution(t *testing.T) {
	path := source(t, t.TempDir(), "main.nutria", `pkg main
fun F(x: Int) Int {
 let y=0
 for i := 1..2 {y+=i}
 if x==0 {ret y}
 ret F(x-1)
}
fun G(x) {match x {case 0 {ret 2} else {ret G(x-1)}}}
fun Main(){Println(F(300),G(300))}
`)
	for _, fuse := range []bool{true, false} {
		var out bytes.Buffer
		m := machine{}
		m.enableBytecode(fuse)
		entry := m.prepare(path, &out, true)
		m.call(entry, entry.decl.Name.At, nil)
		p := m.bytecode.plans[entry.pkg.funcs["F"]]
		if p == nil || m.bytecode.plans[entry.pkg.funcs["G"]] != nil || m.bytecode.executed != 2 || out.String() != "3 2\n" {
			t.Fatalf("fuse=%v output=%q VM entries=%d", fuse, out.String(), m.bytecode.executed)
		}
		count := 0
		for _, ins := range p.ops {
			if ins.op == bcCall && ins.d == bcTailDest {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("got %d self jumps", count)
		}
	}
}
