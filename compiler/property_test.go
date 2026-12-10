package compiler

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func TestIntPropertyGenerationAndReplay(t *testing.T) {
	collect := func(seed uint64) []int64 {
		var values []int64
		failure, err := CheckIntProperty(seed, nil, func(n int64) error {
			values = append(values, n)
			return nil
		})
		if failure != nil || err != nil {
			t.Fatalf("unexpected failure: %v, %v", failure, err)
		}
		return values
	}
	fixed := []int64{math.MinInt64, math.MinInt64 + 1, -9007199254740993, -1, 0, 1, 9007199254740993, math.MaxInt64}
	a, b := collect(1), collect(42)
	if len(a) != len(fixed)+PropertySamples || !reflect.DeepEqual(a[:len(fixed)], fixed) ||
		!reflect.DeepEqual(b[:len(fixed)], fixed) || !reflect.DeepEqual(a, collect(1)) ||
		reflect.DeepEqual(a[len(fixed):], b[len(fixed):]) {
		t.Fatal("generator must preserve fixed inputs and vary deterministically by seed")
	}
	if got := a[len(fixed)]; got != -7995527694508729151 {
		t.Fatalf("first seeded input changed: %d", got)
	}
	replay := int64(math.MinInt64)
	count := 0
	want := errors.New("example failed")
	failure, err := CheckIntProperty(math.MaxUint64, &replay, func(n int64) error {
		count++
		if n != replay {
			t.Fatalf("got %d, want %d", n, replay)
		}
		return want
	})
	if count != 1 || !errors.Is(err, want) || failure == nil || failure.Input != "-9223372036854775808" || failure.Seed != "" || failure.Mode != "replay" {
		t.Fatalf("replay: %d calls, failure=%+v, err=%v", count, failure, err)
	}
	count = 0
	failure, err = CheckIntProperty(1, nil, func(n int64) error {
		count++
		return want
	})
	if count != 1 || !errors.Is(err, want) || failure == nil || failure.Input != "-9223372036854775808" || failure.Seed != "1" || failure.Mode != "" {
		t.Fatalf("expected failure to stop generation: %d calls, failure=%+v, err=%v", count, failure, err)
	}
}
