package lexer

import (
	"reflect"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestTokenReservationBounded(t *testing.T) {
	for _, tc := range []struct {
		name, src          string
		observed, capacity int
	}{
		{"small sparse prefix", "+" + strings.Repeat(" ", 1800), 1, 16},
		{"dense prefix before a sparse suffix", strings.Repeat("+", 16) + strings.Repeat(" ", 1800), 16, 16},
		{"first estimate bounded", strings.Repeat("+", 17) + strings.Repeat(" ", 1800), 17, 512},
		{"large source skips speculative reserve", strings.Repeat("+", 4096), 1, 1},
		{"single long token", strings.Repeat("a", 1800), 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := newScanner("test", tc.src)
			if err != nil {
				t.Fatal(err)
			}
			for len(s.out) < tc.observed {
				if s.i >= len(s.runes) {
					t.Fatal("ran out of input")
				}
				if err := s.next(); err != nil {
					t.Fatal(err)
				}
			}
			if cap(s.out) > tc.capacity {
				t.Fatalf("capacity %d > %d after %d tokens", cap(s.out), tc.capacity, len(s.out))
			}
		})
	}
	s, err := newScanner("test", strings.Repeat(" ", 1800))
	if err != nil {
		t.Fatal(err)
	}
	for s.i < len(s.runes) {
		if err := s.next(); err != nil {
			t.Fatal(err)
		}
	}
	if s.out != nil {
		t.Fatal("whitespace-only input reserved tokens before EOF")
	}
	s.emit(token.EOF, "", s.pos)
	if len(s.out) != 1 || cap(s.out) > 1 {
		t.Fatalf("EOF-only stream has len=%d cap=%d", len(s.out), cap(s.out))
	}
}

func TestTokenReservationScansAgree(t *testing.T) {
	prefix := "\ufeffpkg main\r\n/* first\r\nsecond */\r\n"
	src := prefix + strings.Repeat("let café = \"界\" // note\r\n", 32)
	want, err := Scan("test", src)
	if err != nil {
		t.Fatal(err)
	}
	interactive, incomplete, err := ScanInteractive("test", src)
	if err != nil || incomplete || !reflect.DeepEqual(interactive, want) {
		t.Fatalf("interactive token stream differs (incomplete %v, err %v)", incomplete, err)
	}
	layout, pieces, err := ScanLayout("test", src)
	if err != nil || !reflect.DeepEqual(layout, want) {
		t.Fatalf("layout token stream differs: %v", err)
	}
	if len(want) == 0 || len(pieces) == 0 || want[0].At.Line != 1 || want[0].At.Column != 1 || want[len(want)-1].Kind != token.EOF {
		t.Fatal("lost layout or normalized source positions")
	}
	incompleteTokens, incomplete, err := ScanInteractive("test", src+"/* unfinished")
	if err == nil || !incomplete {
		t.Fatalf("expected recoverable EOF: incomplete=%t err=%v", incomplete, err)
	}
	if len(incompleteTokens) != len(want) {
		t.Fatalf("recoverable EOF returned %d tokens, want %d", len(incompleteTokens), len(want))
	}
	if incompleteTokens[len(incompleteTokens)-1].Kind != token.EOF {
		t.Fatal("recoverable EOF did not end with EOF token")
	}
	if !reflect.DeepEqual(incompleteTokens[:len(incompleteTokens)-1], want[:len(want)-1]) {
		t.Fatal("recoverable EOF changed the preceding token stream")
	}
}

func TestTokenReservationUsesObservedBatch(t *testing.T) {
	s, err := newScanner("bench", strings.Repeat("+", 1200))
	if err != nil {
		t.Fatal(err)
	}
	for len(s.out) < 17 {
		if err := s.next(); err != nil {
			t.Fatal(err)
		}
	}
	if cap(s.out) <= 32 || cap(s.out) > 512 {
		t.Fatalf("expected a bounded adaptive reserve, got %d", cap(s.out))
	}
	for s.i < len(s.runes) {
		if err := s.next(); err != nil {
			t.Fatal(err)
		}
	}
	if len(s.out) != 1200 {
		t.Fatalf("normal growth lost tokens: %d", len(s.out))
	}
}
