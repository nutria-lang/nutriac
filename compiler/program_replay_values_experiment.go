//go:build nutria_experimental_prepared_program

package compiler

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/nutria-lang/nutriac/token"
)

// Capture limits are logical owned payload and structural costs, not Go heap
// or host-provider resource estimates. Check backing sizes before allocation.
type ReplayCaptureLimits struct {
	Events, Nodes, Bytes int
}

type ReplayCaptureStats struct {
	Events, Nodes, Bytes int
}

const (
	maxReplayEvents = 256
	maxReplayNodes  = 65536
	maxReplayBytes  = 4 << 20
)

type replayBudget struct {
	limits  ReplayCaptureLimits
	stats   ReplayCaptureStats
	pending int // Reserved backing slots of not-yet-copied children.
}

func newReplayBudget(l ReplayCaptureLimits) (replayBudget, error) {
	if l.Events == 0 {
		l.Events = 128
	}
	if l.Nodes == 0 {
		l.Nodes = 32768
	}
	if l.Bytes == 0 {
		l.Bytes = 2 << 20
	}
	if l.Events < 1 || l.Events > maxReplayEvents || l.Nodes < 1 || l.Nodes > maxReplayNodes || l.Bytes < 1 || l.Bytes > maxReplayBytes {
		return replayBudget{}, fmt.Errorf("%w: capture limits out of range", ErrReplayUnsupported)
	}
	return replayBudget{limits: l}, nil
}

func (b *replayBudget) take(nodes, size int) error {
	if nodes < 0 || nodes > b.limits.Nodes-b.stats.Nodes-b.pending || size < 0 || size > b.limits.Bytes-b.stats.Bytes-16*b.pending {
		return ErrReplayCaptureLimit
	}
	b.stats.Nodes += nodes
	b.stats.Bytes += size
	return nil
}

// Reservations account for still-outstanding slots in all ancestors before
// allocating a backing array/map, not only the children of the current node.
// Each child consumes its reservation immediately before charging actual work.
func (b *replayBudget) reserve(n int) (int, error) {
	if n < 0 || n > b.limits.Nodes-b.stats.Nodes-b.pending || n > (b.limits.Bytes-b.stats.Bytes-16*b.pending)/16 {
		return 0, ErrReplayCaptureLimit
	}
	previous := b.pending
	b.pending += n
	return previous, nil
}
func (b *replayBudget) restore(previous int) { b.pending = previous }
func (b *replayBudget) node() error {
	if b.pending > 0 {
		b.pending--
	}
	return b.take(1, 16)
}

func (b *replayBudget) text(s string) (string, error) {
	if err := b.take(0, len(s)); err != nil {
		return "", err
	}
	return strings.Clone(s), nil
}

func (b *replayBudget) list(in []any, depth int) ([]any, error) {
	previous, err := b.reserve(len(in))
	if err != nil {
		return nil, err
	}
	defer b.restore(previous)
	if in == nil {
		return nil, nil
	}
	out := make([]any, len(in))
	for i, x := range in {
		v, err := b.value(x, depth)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}
func (b *replayBudget) fields(in map[string]any, depth int) (map[string]any, error) {
	previous, err := b.reserve(len(in))
	if err != nil {
		return nil, err
	}
	defer b.restore(previous)
	if in == nil {
		return nil, nil
	}
	// Check the aggregate key bytes before sorting: a maliciously long
	// shared prefix must not multiply sorting work outside the budget.
	remaining := b.limits.Bytes - b.stats.Bytes - 16*b.pending
	for key := range in {
		if len(key) > remaining {
			return nil, ErrReplayCaptureLimit
		}
		remaining -= len(key)
	}
	var scratch [16]string
	keys := scratch[:0]
	if len(in) > len(scratch) {
		keys = make([]string, 0, len(in))
	}
	for key := range in {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	out := make(map[string]any, len(in))
	for _, key := range keys {
		x := in[key]
		k, err := b.text(key)
		if err != nil {
			return nil, err
		}
		v, err := b.value(x, depth)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

// Copy the supported detached ProgramValue and typed adapter wire shapes.
// Invalid but bounded scalars/nominal labels remain data so Run can diagnose
// them normally. Arbitrary Go objects and cycles/deep trees never enter a receipt.
func (b *replayBudget) value(in any, depth int) (any, error) {
	if depth >= ProgramValueMaxDepth {
		return nil, ErrReplayCaptureLimit
	}
	if err := b.node(); err != nil {
		return nil, err
	}
	switch x := in.(type) {
	case nil, int64, bool, float64:
		return x, nil
	case string:
		return b.text(x)
	case []any:
		return b.list(x, depth+1)
	case map[string]any:
		return b.fields(x, depth+1)
	case ProgramTuple:
		items, err := b.list(x.Items, depth+1)
		return ProgramTuple{Items: items}, err
	case ProgramRecord:
		label, err := b.text(x.Type)
		if err != nil {
			return nil, err
		}
		fields, err := b.fields(x.Fields, depth+1)
		return ProgramRecord{Type: label, Fields: fields}, err
	case ProgramEnum:
		label, err := b.text(x.Type)
		if err != nil {
			return nil, err
		}
		variant, err := b.text(x.Variant)
		return ProgramEnum{Type: label, Variant: variant}, err
	case ProgramResultValue:
		code, err := b.text(x.Code)
		if err != nil {
			return nil, err
		}
		msg, err := b.text(x.Message)
		if err != nil {
			return nil, err
		}
		var v any
		if x.Value != nil || x.OK {
			previous, reserveErr := b.reserve(1)
			if reserveErr != nil {
				return nil, reserveErr
			}
			defer b.restore(previous)
			v, err = b.value(x.Value, depth+1)
		}
		return ProgramResultValue{OK: x.OK, Value: v, Code: code, Message: msg}, err
	case ProgramDict:
		if len(x.Entries) > (b.limits.Nodes-b.stats.Nodes-b.pending)/2 {
			return nil, ErrReplayCaptureLimit
		}
		previous, err := b.reserve(2 * len(x.Entries))
		if err != nil {
			return nil, err
		}
		defer b.restore(previous)
		var entries []ProgramDictEntry
		if x.Entries != nil {
			entries = make([]ProgramDictEntry, len(x.Entries))
		}
		for i, e := range x.Entries {
			k, err := b.value(e.Key, depth+1)
			if err != nil {
				return nil, err
			}
			v, err := b.value(e.Value, depth+1)
			if err != nil {
				return nil, err
			}
			entries[i] = ProgramDictEntry{Key: k, Value: v}
		}
		return ProgramDict{Entries: entries}, nil
	default:
		return nil, fmt.Errorf("%w: capture value kind %T", ErrReplayUnsupported, in)
	}
}
func (b *replayBudget) strings(in []string) ([]string, error) {
	previous, err := b.reserve(len(in))
	if err != nil {
		return nil, err
	}
	defer b.restore(previous)
	if in == nil {
		return nil, nil
	}
	out := make([]string, len(in))
	for i, x := range in {
		if err := b.node(); err != nil {
			return nil, err
		}
		v, err := b.text(x)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}
func (b *replayBudget) diagnostic(d *token.Diagnostic) (*token.Diagnostic, error) {
	if d == nil {
		return nil, nil
	}
	if err := b.take(1, 128); err != nil {
		return nil, err
	}
	out := *d
	for _, s := range []*string{&out.At.File, &out.Code, &out.Message, &out.Hint, &out.SourceLine} {
		v, err := b.text(*s)
		if err != nil {
			return nil, err
		}
		*s = v
	}
	details, err := b.strings(out.Details)
	if err != nil {
		return nil, err
	}
	out.Details = details
	return &out, nil
}
func replayListEqual(a, b []any) bool {
	if len(a) != len(b) {
		return false
	}
	for i, v := range a {
		if !replayValueEqual(v, b[i]) {
			return false
		}
	}
	return true
}
func replayFieldsEqual(a, b map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		w, ok := b[k]
		if !ok || !replayValueEqual(v, w) {
			return false
		}
	}
	return true
}

// Compare only bounded owned data trees. Map insertion order in Go record
// fields is not guest-observable; ProgramDict entry order is.
func replayValueEqual(a, b any) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case int64:
		y, ok := b.(int64)
		return ok && x == y
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case float64:
		y, ok := b.(float64)
		return ok && math.Float64bits(x) == math.Float64bits(y)
	case string:
		y, ok := b.(string)
		return ok && x == y
	case []any:
		y, ok := b.([]any)
		return ok && replayListEqual(x, y)
	case map[string]any:
		y, ok := b.(map[string]any)
		return ok && replayFieldsEqual(x, y)
	case ProgramTuple:
		y, ok := b.(ProgramTuple)
		return ok && replayListEqual(x.Items, y.Items)
	case ProgramEnum:
		y, ok := b.(ProgramEnum)
		return ok && x == y
	case ProgramRecord:
		y, ok := b.(ProgramRecord)
		return ok && x.Type == y.Type && replayFieldsEqual(x.Fields, y.Fields)
	case ProgramResultValue:
		y, ok := b.(ProgramResultValue)
		return ok && x.OK == y.OK && x.Code == y.Code && x.Message == y.Message && replayValueEqual(x.Value, y.Value)
	case ProgramDict:
		y, ok := b.(ProgramDict)
		if !ok || len(x.Entries) != len(y.Entries) {
			return false
		}
		for i, e := range x.Entries {
			if !replayValueEqual(e.Key, y.Entries[i].Key) || !replayValueEqual(e.Value, y.Entries[i].Value) {
				return false
			}
		}
		return true
	}
	return false
}
