package compiler

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestTextWordCountsMatchesScript(t *testing.T) {
	root := t.TempDir()
	source(t, root, "input.txt", "\u0301 Café CAFE\u0301; Café CAFÉ 12 don't\r\n\n日本語 co-op Ａ K İ Σ")
	source(t, root, "empty.txt", "")
	entry := source(t, root, "main.nutria", `pkg main
import (io/text, enc/json, collections/dict)
fun Main() {
  let lines = text.Lines("input.txt")
  let prior = {}
  for line := lines {
    for word := text.Words(line) {
      let key = text.Lower(word)
      prior[key] = dict.Get(prior, key, 0) + 1
    }
  }
  let counted = text.WordCounts(lines, "lower")
  Println(json.Dumps(prior))
  Println(json.Dumps(counted))
  for key, count := counted { Println(key, count) }
  let exact = text.WordCounts(lines)
  Println(exact["Café"], exact["CAFÉ"])
  Println(json.Dumps(text.WordCounts(text.Lines("empty.txt"), "exact")))
}`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(out.String(), "\n")
	if len(rows) != 16 || rows[0] != rows[1] ||
		strings.Join(rows[2:13], "\n") != "café 3\ncafe\u0301 1\ndon 1\nt 1\n日本語 1\nco 1\nop 1\nａ 1\nk 1\ni 1\nσ 1" ||
		rows[13] != "2 1" || rows[14] != "{}" {
		t.Fatalf("got %q", out.String())
	}
}

func TestTextWordCountsGuards(t *testing.T) {
	root := t.TempDir()
	source(t, root, "bad.txt", "word\n\xff")
	source(t, root, "long.txt", strings.Repeat("a", textLineLimit+1))
	for _, tc := range []struct{ call, want string }{
		{`text.WordCounts()`, "expects a text line stream and optional case mode"},
		{`text.WordCounts("bad.txt")`, "expects a text line stream, got string"},
		{`text.WordCounts(text.Lines("missing.txt"), true)`, "case mode must be"},
		{`text.WordCounts(text.Lines("missing.txt"))`, "file not found"},
		{`text.WordCounts(text.Lines("bad.txt"))`, "line 2 is not valid UTF-8"},
		{`text.WordCounts(text.Lines("long.txt"))`, "exceeds 65536 byte line limit"},
	} {
		entry := source(t, root, "main.nutria", textImports+`fun Main() { Println(json.Dumps(`+tc.call+`)) }`)
		var out bytes.Buffer
		if err := Run(entry, &out); err == nil || !strings.Contains(err.Error(), tc.want) || out.Len() != 0 {
			t.Errorf("%s: err=%v output=%q, wanted %q and no output", tc.call, err, out.String(), tc.want)
		}
	}
}

func TestTextWordCountsDistinctLimit(t *testing.T) {
	root := t.TempDir()
	var data strings.Builder
	for i := 0; i <= textWordKeyLimit; i++ {
		n := i
		var word [4]byte
		for j := range word {
			word[j] = 'a' + byte(n%26)
			n /= 26
		}
		data.Write(word[:])
		if i < textWordKeyLimit {
			data.WriteByte('\n')
		}
	}
	source(t, root, "at-max.txt", data.String()[:textWordKeyLimit*5])
	source(t, root, "over-max.txt", data.String())
	entry := source(t, root, "main.nutria", textImports+`fun Main() {
  Println(Len(text.WordCounts(text.Lines("at-max.txt"))))
  text.WordCounts(text.Lines("over-max.txt"))
}`)
	var out bytes.Buffer
	if err := Run(entry, &out); err == nil || !strings.Contains(err.Error(), "exceeds 65536 distinct words") || out.String() != "65536\n" {
		t.Fatalf("err=%v output=%q", err, out.String())
	}
}

func TestTextWordCountsMetering(t *testing.T) {
	root := t.TempDir()
	path := textLines{path: "fixture.txt"}
	// 33 punctuation bytes, a blank line, then a three-word line:
	// (1+2) + (1+0) + (1+1+3) = 9 steps.
	source(t, root, path.path, strings.Repeat("!", 33)+"\r\n\na b A")
	m := &machine{root: root, out: io.Discard, steps: 999991}
	m.textWordCounts(token.Pos{}, []any{path, "lower"})
	if m.steps != 1000000 {
		t.Fatalf("steps=%d want 1000000", m.steps)
	}
	m.steps = 999992
	defer func() {
		err, ok := recover().(*token.Diagnostic)
		if !ok || !strings.Contains(err.Message, "execution step limit exceeded") {
			t.Fatalf("got %v, want execution step limit diagnostic", err)
		}
	}()
	m.textWordCounts(token.Pos{}, []any{path})
}
