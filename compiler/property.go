package compiler

import (
	"math"
	"strconv"
)

const DefaultPropertySeed uint64 = 1
const PropertySamples = 128

// PropertyFailure describes the first failed input in exact decimal text.
// These strings can round-trip through browser JSON without losing precision.
type PropertyFailure struct {
	Input string `json:"input"`
	Seed  string `json:"seed"`
}

// CheckIntProperty checks fixed boundary inputs, then seeded Ints.
// The caller must provide an isolated test invocation for each input.
func CheckIntProperty(seed uint64, replay *int64, run func(int64) error) (*PropertyFailure, error) {
	check := func(n int64) (*PropertyFailure, error) {
		if err := run(n); err != nil {
			return &PropertyFailure{Input: strconv.FormatInt(n, 10), Seed: strconv.FormatUint(seed, 10)}, err
		}
		return nil, nil
	}
	if replay != nil {
		return check(*replay)
	}
	for _, n := range [...]int64{math.MinInt64, math.MinInt64 + 1, -9007199254740993, -1, 0, 1, 9007199254740993, math.MaxInt64} {
		if failure, err := check(n); err != nil {
			return failure, err
		}
	}
	// SplitMix64 specifies the bit sequence independently of Go and JS randomness.
	state := seed
	for i := 0; i < PropertySamples; i++ {
		state += 0x9e3779b97f4a7c15
		z := state
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		if failure, err := check(int64(z ^ (z >> 31))); err != nil {
			return failure, err
		}
	}
	return nil, nil
}
