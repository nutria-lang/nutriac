package compiler

import (
	"strings"

	"github.com/nutria-lang/nutriac/token"
)

const (
	textWordKeyLimit  = 64 << 10
	textWordStepBytes = 32
)

func (m *machine) textWordCounts(at token.Pos, args []any) any {
	if len(args) < 1 || len(args) > 2 {
		m.fail(at, "text.WordCounts expects a text line stream and optional case mode")
	}
	lines, ok := args[0].(textLines)
	if !ok {
		m.fail(at, "text.WordCounts expects a text line stream, got %s", typeName(args[0]))
	}
	lower := false
	if len(args) == 2 {
		mode, ok := args[1].(string)
		if !ok || (mode != "exact" && mode != "lower") {
			m.fail(at, "text.WordCounts case mode must be \"exact\" or \"lower\"")
		}
		lower = mode == "lower"
	}
	counts := newOrdered(false)
	m.loopTextLines(at, lines, func(line string) bool {
		// Charge for each delivered line (including empty lines) and for
		// scanning the content in byte blocks, before doing the native work.
		m.charge(at, 1+(len(line)+textWordStepBytes-1)/textWordStepBytes)
		m.scanWordRuns(at, line, false, func(word string) {
			m.step(at) // One tally operation, including any case conversion.
			if lower {
				word = strings.ToLower(word)
			}
			if old, ok := counts.items[word]; ok {
				counts.items[word] = old.(int64) + 1
				return
			}
			if len(counts.keys) >= textWordKeyLimit {
				m.fail(at, "text.WordCounts exceeds %d distinct words", textWordKeyLimit)
			}
			// Don't let a small key retain an entire line's backing string.
			if ExperimentalResourceRuntimeAvailable && m.resourceActive() {
				m.resourceGrowth(at, runtimeResourceDict, 1)
			}
			counts.put(strings.Clone(word), int64(1))
		})
		return false
	})
	return counts
}
