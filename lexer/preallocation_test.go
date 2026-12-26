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
		{"long trailing whitespace does not inflate reserve", strings.Repeat("+", 17) + strings.Repeat(" ", 1800), 17, 40},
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

// Exercise valid programs, not just isolated dense operator prefixes.
func TestLongCommentDoesNotInflateTokenCapacity(t *testing.T) {
	prefix := "pkg main\nfun Main() {\nlet n = 1+2+3+4+5\nPrintln(n)\n}\n"
	for _, tc := range []struct{ name, src string }{
		{"line", prefix + "//" + strings.Repeat("x", 1800)},
		{"block", prefix + "/*" + strings.Repeat("x", 1800) + "*/"},
		{"short comment before long", prefix + "// short\n/*" + strings.Repeat("x", 1750) + "*/"},
		{"unicode and normalized CRLF", "\ufeff" + strings.ReplaceAll(strings.ReplaceAll(strings.Replace(prefix, "let n", "let café", 1), "Println(n)", "Println(café)"), "\n", "\r\n") + "//" + strings.Repeat("界", 1800)},
		{"middle", "pkg main\nfun Main() {\nlet n = 1+2+3+4+5\n/*" + strings.Repeat("x", 1500) + "*/\nPrintln(n)\n}"},
		{"trailing whitespace", prefix + strings.Repeat(" ", 1800)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scan, err := Scan("test", tc.src)
			if err != nil {
				t.Fatal(err)
			}
			if len(scan) < 17 || cap(scan) > 2*len(scan) {
				t.Fatalf("small token stream retains len=%d cap=%d", len(scan), cap(scan))
			}
			interactive, incomplete, err := ScanInteractive("test", tc.src)
			if err != nil || incomplete || !reflect.DeepEqual(scan, interactive) || cap(interactive) > 2*len(interactive) {
				t.Fatalf("interactive mismatch: incomplete=%t err=%v cap=%d", incomplete, err, cap(interactive))
			}
			layout, pieces, err := ScanLayout("test", tc.src)
			if err != nil || !reflect.DeepEqual(scan, layout) || cap(layout) > 2*len(layout) {
				t.Fatalf("layout mismatch: err=%v cap=%d", err, cap(layout))
			}
			if tc.name != "trailing whitespace" {
				found := false
				for _, piece := range pieces {
					if piece.Kind == Comment && len([]rune(piece.Raw)) >= 1500 {
						found = true
					}
				}
				if !found {
					t.Fatal("lost long comment trivia")
				}
			}
		})
	}
}

func TestCapacityHintDoesNotChangeScanning(t *testing.T) {
	prefix := "pkg main\nfun Main() {\nlet n = 1+2+3+4+5\n"
	for _, src := range []string{
		prefix + "Println(\"https://example.test/" + strings.Repeat("x", 1500) + "\")\n}",
		prefix + "Println(\"/*" + strings.Repeat("x", 1500) + "\")\n}",
		prefix + "/*" + strings.Repeat("x\n", 800) + "*/\nPrintln(n)\n}",
		prefix + strings.Repeat("Println(n/2)\n", 100) + "}",
	} {
		// Bypass only the reserve by constructing the original scanner output
		// using ordinary append semantics. Every lexical token and position
		// must match the public scan, including newline tokens in comments.
		s, err := newScanner("test", src)
		if err != nil {
			t.Fatal(err)
		}
		// An initial capacity larger than the one-shot trigger makes emit's
		// reserve branch a no-op even when it observes 16 tokens.
		s.out = make([]token.Token, 0, 512)
		for s.i < len(s.runes) {
			if err := s.next(); err != nil {
				t.Fatal(err)
			}
		}
		s.emit(token.EOF, "", s.pos)
		got, err := Scan("test", src)
		if err != nil || !reflect.DeepEqual(got, s.out) {
			t.Fatalf("scan diverged from unhinted stream: %v", err)
		}
		if strings.Contains(src, "x\nx\n") {
			n := 0
			for _, tok := range got {
				if tok.Kind == token.NL {
					n++
				}
			}
			if n < 800 {
				t.Fatalf("lost block comment newlines: %d", n)
			}
		}
	}
	src := prefix + "/*" + strings.Repeat("x", 1800)
	got, incomplete, err := ScanInteractive("test", src)
	if err == nil || !incomplete || len(got) == 0 || got[len(got)-1].Kind != token.EOF || cap(got) > 2*len(got) {
		t.Fatalf("unexpected incomplete comment: incomplete=%t err=%v len=%d cap=%d", incomplete, err, len(got), cap(got))
	}
}

// Preserve useful speculation when a newline-heavy comment emits real
// tokens or comment markers are quoted. Assert the actual one-shot reserve
// before later Go slice growth can hide an allocation regression.
func TestTokenReservationNewlinesAndQuotedMarkers(t *testing.T) {
	prefix := "pkg main\nfun Main() {\nlet n = 1+2+3+4+5\n"
	dense := strings.Repeat("Println(n)       \n", 50) + "}"
	for _, tc := range []struct{ name, src string }{
		{"block comment newlines", prefix + "/*" + strings.Repeat("x\n", 800) + "*/\nPrintln(n)\n}"},
		{"quoted block marker", prefix + "Println(\"/*\")\n" + dense},
		{"escaped quote before marker", prefix + "Println(\"a\\\"/*\")\n" + dense},
		{"quoted line marker", prefix + "Println(\"//\", " + strings.Repeat("n, ", 140) + "n)\n}"},
		{"raw multiline marker", prefix + "Println(\"\"\"\n/*\n\"\"\")\n" + dense},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := newScanner("test", tc.src)
			if err != nil {
				t.Fatal(err)
			}
			for len(s.out) < 17 && s.i < len(s.runes) {
				if err := s.next(); err != nil {
					t.Fatal(err)
				}
			}
			if len(s.out) < 17 {
				t.Fatal("fixture does not reach the reserve")
			}
			want := min(512, 16+(len(s.runes)-s.i)/3)
			if want <= 32 || cap(s.out) != want {
				t.Fatalf("capacity %d, want original useful reserve %d", cap(s.out), want)
			}
			if _, err := Scan("test", tc.src); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestProbeSourceRetentionBounded(t *testing.T) {
	for _, tc := range []struct {
		name, src  string
		normalized int
		retained   bool
	}{
		{"below eligibility", strings.Repeat("a", 383), 383, false},
		{"eligible minimum", strings.Repeat("a", 384), 384, true},
		{"eligible Unicode upper bound", "\ufeff" + strings.Repeat("界", 2048), 2048, true},
		{"above eligibility", strings.Repeat("a", 2049), 2049, false},
		{"large normalized CRLF", strings.Repeat("let x = 1\r\n", 25000), 250000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := newScanner("test", tc.src)
			if err != nil {
				t.Fatal(err)
			}
			if len(s.runes) != tc.normalized || (s.source != "") != tc.retained {
				t.Fatalf("normalized runes %d, retained %d bytes; want %d, retained=%t", len(s.runes), len(s.source), tc.normalized, tc.retained)
			}
		})
	}
}

func TestManyQuotedTokensBeforeFirstComment(t *testing.T) {
	src := "pkg main\nfun Main() {\nlet n = 1+2+3+4+5\n" + strings.Repeat("Println(\"\")\n", 100) + "}\n"
	// The first slash appears only after every quoted token; ensure
	// skipping quotes does not lose the eventual real comment estimate.
	commented := src + "//" + strings.Repeat("x", 600)
	first, err := Scan("test", src)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Scan("test", commented)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != len(second) || !reflect.DeepEqual(first[:len(first)-1], second[:len(second)-1]) {
		t.Fatal("comment changed program token stream")
	}
	if cap(first) != cap(second) {
		t.Fatalf("long trailing comment changed token capacity: %d vs %d", cap(first), cap(second))
	}
}
