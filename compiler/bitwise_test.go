package compiler

import (
	"bytes"
	"errors"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/nutria-lang/nutriac/token"
)

func TestBitwiseLanguage(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
fun Main() {
    Println(1 << 2 + 1, 3 & 1 == 1, 1 + 2 << 1, 1 | 3 ^ 3 & 1)
    Println(~0, ~-1, -8 >> 1, -1 << 63, 1 << 62, -8 >> 63)
    let out = 2
    out <<= 3
    out >>= 1
    out |= 2
    out ^= 3
    out &= 6
    let d = {"mask":2,"keys":0}
    d[Key(d)] <<= Set(d)
    Println(out, d["mask"], d["keys"])
    Println(0..1 << 2, true || (1 << 64 == 0))
}
fun Key(d) { d["keys"] += 1; ret "mask" }
fun Set(d) { d["mask"] = 999; ret 1 }
`)
	var out bytes.Buffer
	want := "8 true 6 3\n-1 0 -4 -9223372036854775808 4611686018427387904 -1\n0 4 1\n0..4..1 true\n"
	if err := Run(entry, &out); err != nil || out.String() != want {
		t.Fatalf("err=%v\nout=%q\nwant=%q", err, out.String(), want)
	}
}

func TestBitwiseAndRepeatDiagnostics(t *testing.T) {
	for _, c := range []struct{ body, code, message string }{
		{`Println(1 & true)`, token.InvalidBitwise, "expected two Int"},
		{`Println(true | false)`, token.InvalidBitwise, "expected two Int"},
		{`Println(~1.0)`, token.InvalidBitwise, "expected Int"},
		{`Println(5 >> 1.0)`, token.InvalidBitwise, "expected two Int"},
		{`Println(1 << -1)`, token.InvalidBitwise, "between 0 and 63"},
		{`Println(-8 >> 64)`, token.InvalidBitwise, "between 0 and 63"},
		{`Println(1 << 63)`, token.InvalidBitwise, "integer overflow"},
		{`Println(-2 << 63)`, token.InvalidBitwise, "integer overflow"},
		{`let a = 3; a <<= 63`, token.InvalidBitwise, "integer overflow"},
		{`let d = {}; d["missing"] |= 1`, "", "missing dictionary key"},
		{`text.Repeat("x",-1)`, token.InvalidRepeat, "non-negative"},
		{`text.Repeat("",-1)`, token.InvalidRepeat, "non-negative"},
		{`text.Repeat("x",1.0)`, token.InvalidRepeat, "expected a String and an Int"},
		{`text.Repeat(1,2)`, token.InvalidRepeat, "expected a String and an Int"},
		{`text.Repeat("x")`, token.InvalidRepeat, "expected a String and an Int"},
		{`text.Repeat("🌱",262145)`, token.InvalidRepeat, "exceeds 1 MiB"},
		{`text.Repeat("🌱",9223372036854775807)`, token.InvalidRepeat, "exceeds 1 MiB"},
	} {
		t.Run(c.body, func(t *testing.T) {
			entry := source(t, t.TempDir(), "main.nutria", "pkg main\nimport io/text\nfun Main() { "+c.body+" }\n")
			var out bytes.Buffer
			var d *token.Diagnostic
			err := RunWithSource(entry, &out)
			if !errors.As(err, &d) || c.code != "" && d.Code != c.code ||
				!strings.Contains(d.Message, c.message) || d.At.Line != 3 || out.Len() != 0 {
				t.Fatalf("err=%v out=%q", err, out.String())
			}
		})
	}
}

func TestRepeatUnicodeAndAllocationLimit(t *testing.T) {
	entry := source(t, t.TempDir(), "main.nutria", `pkg main
import io/text
fun Main() {
    Println(text.Repeat("🌱é",2), Len(text.Repeat("",9223372036854775807)))
    Println(Len(text.Repeat("é",0)), Len(text.Repeat("🌱",262144)))
}
`)
	var out bytes.Buffer
	if err := Run(entry, &out); err != nil || out.String() != "🌱é🌱é 0\n0 262144\n" {
		t.Fatalf("err=%v out=%q", err, out.String())
	}
}

func TestLeftShiftAgainstExactIntegers(t *testing.T) {
	values := []int64{math.MinInt64, math.MinInt64 + 1, -6148914691236517205, -(1 << 62), -3, -2, -1, 0, 1, 2, 3, 1 << 62, 6148914691236517205, math.MaxInt64 - 1, math.MaxInt64}
	for _, val := range values {
		for i := int64(0); i < 64; i++ {
			want := new(big.Int).Lsh(big.NewInt(val), uint(i))
			var got int64
			var err error
			m := machine{}
			func() {
				defer m.captureDiagnostic(&err)
				got = m.bitwise(token.Pos{}, "<<", val, i)
			}()
			if want.IsInt64() && (err != nil || got != want.Int64()) || !want.IsInt64() && err == nil {
				t.Fatalf("%d << %d: got %d, %v; exact result %s", val, i, got, err, want)
			}
		}
	}
}
