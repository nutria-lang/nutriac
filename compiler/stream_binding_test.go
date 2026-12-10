package compiler

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStreamBindingValuesStayStable(t *testing.T) {
	root := t.TempDir()
	// More than one reader buffer, so the reader actually reuses its storage.
	input := "first.txt\r\n\n" + strings.Repeat("filler.md\n", 9500) + "last.txt"
	source(t, root, "lines.txt", input)
	entry := source(t, root, "main.nutria", `pkg main
import (glob, io/text, collections/list)
fun Identity(x: String) { ret x }
fun ReadFirst(lines) {
    for first := lines { ret first }
    ret ""
}
fun Main() {
    let saved = []
    let suffix = text.HasSuffix
    let pattern = glob.Compile("**/*.txt")
    let lines = text.Lines("lines.txt")
    Println(ReadFirst(lines))
    for line := lines {
        if !suffix(line, ".txt") { continue }
        if !glob.Match(pattern, line) { continue }
        let captured = fun() { ret line }
        list.Append(saved, Identity(line))
        line = "updated"
        Println(captured(), line)
    }
    for item := saved { Println(item) }
    for line := text.StdinLines() {
        Println(text.Contains(line, line))
        break
    }
    Println(text.ReadLine())
}
`)
	var out bytes.Buffer
	err := RunWithOptions(entry, &out, RunOptions{Input: strings.NewReader("\nnext\n")})
	want := "first.txt\nfirst.txt updated\nlast.txt updated\nfirst.txt\nlast.txt\ntrue\nnext\n"
	if err != nil || out.String() != want {
		t.Fatalf("output %q, error %v; want %q", out.String(), err, want)
	}
}

const streamAllocationProgram = `pkg main
import (glob, io/text)
fun Main() {
    let pattern = glob.Compile("docker/**/*.txt")
    for line := text.StdinLines() {
        if text.HasSuffix(line, ".txt") && glob.Match(pattern, line) {}
    }
}
`

func streamFilterRunner(t testing.TB) func(string) {
	t.Helper()
	entry := filepath.Join(t.TempDir(), "main.nutria")
	if err := os.WriteFile(entry, []byte(streamAllocationProgram), 0600); err != nil {
		t.Fatal(err)
	}
	return func(input string) {
		if err := RunWithOptions(entry, io.Discard, RunOptions{Input: strings.NewReader(input)}); err != nil {
			t.Fatal(err)
		}
	}
}

const streamAllocationLine = "docker/sub/example.txt\n"

func TestStreamFilterAllocations(t *testing.T) {
	run := streamFilterRunner(t)
	short := strings.Repeat(streamAllocationLine, 128)
	long := strings.Repeat(streamAllocationLine, 1152)
	small := testing.AllocsPerRun(5, func() { run(short) })
	large := testing.AllocsPerRun(5, func() { run(long) })
	// Subtract fixed startup. The reader must copy each line once; a second
	// heap allocation per nonempty line means the boxing has returned.
	if got := (large - small) / 1024; got >= 1.5 {
		t.Fatalf("incremental allocations per line = %.2f, want less than 1.5", got)
	}
}

func benchStreamGlobFilter(b *testing.B) {
	run := streamFilterRunner(b)
	const lines = 25_000
	input := strings.Repeat(streamAllocationLine, lines)
	b.SetBytes(int64(len(input)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		run(input)
	}
}
