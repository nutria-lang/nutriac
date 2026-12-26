# ADR 0042: Bounded, lazy lexer token preallocation

Status: Proposed (local experiment, 2026-12-26)

## Context

Every lexer entry point accumulates tokens in a growing slice. Ordinary
scripts repeatedly allocate and copy token storage; allocating a large
slice from source size alone is unsafe for sparse, comment-heavy, or
malformed inputs. The release binaries also have little ARM64 size headroom.

## Decision

Keep a single token emission path for Scan, ScanInteractive and ScanLayout.
Reserve at most 16 entries on the first actual token when the remaining
normalized input is at least 16 runes and the source is at most 2,048 runes.
After 16 observed tokens, estimate remaining capacity with three runes per
token, reserve only when that would exceed twice the current capacity, and
cap the estimate at 512 entries. For larger sources and exhausted sources,
retain ordinary slice growth. The estimate is an optimization, never a
token limit. Parsing, comment trivia, Unicode normalization, positions,
incomplete input and diagnostics are unchanged; layout pieces are not
preallocated.

The shared emitter is deliberately non-inlined: the initial size-only
candidate duplicated reservation logic at every token kind and exceeded
Darwin ARM64's fixed 7% size tolerance. The shared call path reduces the
binary and preserves the existing append semantics.

## Evidence

Apple M1, Go 1.27.4, GOMAXPROCS=1; five randomized paired 120 ms benchmark
blocks, same files from main bc54001. Warm lexer/parser timings exclude
CLI startup; table shows configuration medians and median paired time
reduction. Allocation bytes are cumulative, not peak memory.

| Parser workload | Before | After | Paired reduction | Bytes/op before → after |
|---|---:|---:|---:|---:|
| Hello World | 2.456 µs | 2.190 µs | 12.6% | 6,544 → 5,392 |
| Sales Report | 40.712 µs | 37.419 µs | 7.5% | 76,464 → 63,280 |
| Records | 18.754 µs | 16.872 µs | 10.7% | 36,672 → 28,864 |
| Regex Log | 64.945 µs | 58.966 µs | 7.8% | 151,744 → 101,696 |
| Fractal | 19.572 µs | 17.856 µs | 9.2% | 38,488 → 31,960 |

Lexing these fixtures improved 10.9–17.6% in paired medians. Lexer-only
allocation traffic fell most for Regex Log (104,360 → 54,312 B/op).
64 KiB sparse/large examples and dense 65,536-token input retained normal
growth with unchanged allocation counts; a small malformed input after
one token added 1,200 B/op and typically cost 0.14 µs more. Sparse inputs
with very few tokens never trigger the larger estimate; a dense prefix
can still overestimate a following sparse suffix, bounded to 512 reserved
entries. An unrestricted estimate and alternate density-based growth
schemes were rejected for excess allocations or regressions in held-out
examples. No new dependency, syntax, runtime limit or automatic
specialization changes. Exact Scan, ScanInteractive and ScanLayout JSON output (token values, positions, trivia, incomplete status and diagnostics) matched baseline across 2,066 inputs, including every checked-in example and 2,000 deterministic generated inputs. Native default and combined experimental suites, Go 1.21.13, vet and lexer/parser race tests passed. Raw harness and samples kept outside the PR.

## Consequences

This primarily reduces work in ordinary scripts, tests and formatting;
it does not guarantee a speedup for generated dense files or the whole CLI.
The bounded capacities are heuristic and should be revisited only with
representative workloads and exact token, diagnostic and size parity.
