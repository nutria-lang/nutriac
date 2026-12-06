package compiler

import (
	"bytes"
	"strings"
	"testing"
)

func TestScriptArgIsolationAndBounds(t *testing.T) {
	const src = `pkg main
import (collections/list, enc/json, os/cli)
fun Main() {
    let values = cli.Args()
    list.Append(values, "changed")
    Println(json.Dumps(cli.Args()))
}
`
	p := source(t, t.TempDir(), "main.nutria", src)
	var out bytes.Buffer
	opts := RunOptions{Args: []string{"first", "-n", "last value"}}
	if err := RunWithOptions(p, &out, opts); err != nil || out.String() != "[\"first\",\"-n\",\"last value\"]\n" {
		t.Fatalf("args were changed: stdout %q, err %v", out.String(), err)
	}
	out.Reset()
	if err := Run(p, &out); err != nil || out.String() != "[]\n" {
		t.Fatalf("args leaked between runs: stdout %q, err %v", out.String(), err)
	}
	for _, invalid := range [][]string{
		make([]string, maxScriptArgs+1),
		{strings.Repeat("a", maxScriptArgBytes), "b"},
		{"\xff"},
	} {
		out.Reset()
		if err := RunWithOptions(p, &out, RunOptions{Args: invalid}); err == nil || out.Len() != 0 {
			t.Fatalf("accepted invalid args: stdout %q, err %v", out.String(), err)
		}
	}
}
