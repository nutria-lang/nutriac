package compiler

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestREPLStateBudgetHandlesAliasesAndCycles(t *testing.T) {
	x := &list{}
	d := newOrdered(false)
	x.items = []any{x, d}
	d.put("loop", x)
	if !replStateFits(map[string]any{"list": x, "alias": x, "dict": d}, nil) {
		t.Fatal("small shared cycle was rejected")
	}
	if replStateFits(map[string]any{"nested": &list{items: make([]any, 0, replStateLimit/16)}}, nil) {
		t.Fatal("large empty capacity was not counted")
	}
}

func TestREPLStateBudgetEndsOnlyTheOverLimitSession(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "big.txt"), []byte(strings.Repeat("a", sourceLimit)), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	session, err := NewREPL(root, &out)
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range []string{"import io/text", "import collections/list", "let xs = []"} {
		if err := session.Eval(line); err != nil {
			t.Fatalf("startup %d: %v", i, err)
		}
	}
	for i := 0; i < 20; i++ {
		err = session.Eval(`let _ = list.Append(xs, text.Load("big.txt"))`)
		if err != nil {
			break
		}
	}
	if !errors.Is(err, ErrREPLStateLimit) {
		t.Fatalf("expected state budget failure, got %v", err)
	}
	if err := session.Eval("99"); !errors.Is(err, ErrREPLStateLimit) || out.Len() != 0 {
		t.Fatalf("exhausted session executed again: %v, %s", err, out.String())
	}
	next, err := NewREPL(root, &out)
	if err != nil {
		t.Fatal(err)
	}
	if err := next.Eval("2 + 3"); err != nil || out.String() != "5\n" {
		t.Fatalf("new session failed: %v, %s", err, out.String())
	}
}
