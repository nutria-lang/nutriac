# ADR 0042: Bounded, lazy lexer token preallocation

Status: Accepted in v0.52.0 (PR #126); comment-aware refinement below.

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

## Follow-up: long trivia after a dense prefix (2026-12-26)

The original estimate could reserve 512 tokens for a small valid program
followed by an 1,800-character comment. Reducing the universal reserve cap
or using staged 4x/8x growth recovered that case but increased allocations
and latency for representative ordinary scripts.

Only when the same 17th-token estimate has at least 384 normalized runes
remaining, use the normalized source bytes aligned to the current rune
position to conservatively discount trailing horizontal whitespace and
long potential line/block comment spans (128 bytes or more). Count
long block-comment newlines as one slot each, and discount other comment
runes before dividing the estimate by three. Ignore markers inside regular
quoted strings, honoring escaped characters; conservatively stop the probe
at a raw multiline literal rather than duplicating its indentation-aware
lexer. Unicode spans are counted in runes instead of bytes. This remains
a bounded allocation hint, not a second authoritative lexer; ordinary
append growth handles underestimates. No token, diagnostic, position or layout
decisions use the hint. No extra allocation is required for the probe; the
previous 2,048-rune source limit and 512-token estimate cap still apply.

On Apple M1, Go 1.27.4, five randomized paired 100 ms blocks against the
released lexer, the valid 1,800-character trailing line or block comment
reduced lexer allocation traffic from 50,704 to 12,432 B/op (75.5%).
Parser traffic dropped from 53,408 to 15,136 B/op and paired parsing time
fell 15.9% for line comments and 12.1% for block comments. The same
recovery applies to trailing spaces and long comments in the middle of a
program. The five pinned ordinary workloads preserved allocation bytes
and counts; paired Scan/Parse/Layout timing changes were all within 2%.
Complete Scan, ScanInteractive and ScanLayout output matched across 2,074
inputs, including comments, Unicode, malformed input and generated cases.
Default/accelerated Go tests, lexer/parser race and Go 1.21.13 tests,
vet, and all eight separate native size gates passed locally.

Review follow-up: counting block-comment newlines after the three-runes-per-token
estimate and ignoring quoted comment markers restore the stock allocation
profile for both review witnesses. The 800-newline fixture recovers from
136,592 to 114,832 lexer B/op (51 to 50 allocations); the quoted block
marker followed by 50 code lines recovers from 48,752 to 32,624 B/op
(452 to 449 allocations). The 1,800-character trailing-comment fixture
remains at 12,432 B/op and 49 allocations. Tests now assert the one-shot
reserve itself for newline-heavy and quoted-marker inputs, before slice
growth can mask the regression.
The final byte-search refinement retains the previous PR allocation bytes and
counts across all five pinned Scan/Parse workloads; three randomized paired
70 ms blocks had timing differences within 2%.

A second review found overlapping slash searches on quote-heavy inputs
and retention of a normalized source copy even when a large file could
never use the probe. The final implementation retains the normalized
string only for 384–2,048 normalized runes. One initial no-slash fast path
and a forward-only quote/slash search bound marker probing to linear work
in the eligible suffix. The 100-quote hint-only probe fell from about
2.53 to 1.64 µs and the 500-empty-string stress probe from 11.9 to
6.23 µs (two 100 ms runs, Apple M1). Both probes allocated zero bytes.
The scanner no longer retains the 2.5 MB normalized string on the
large CRLF witness after constructing its rune buffer; this is a live
reference reduction, not a claim about cumulative allocation traffic.

Three randomized paired 70 ms blocks on the five pinned ordinary programs
showed identical Scan/Parse allocation bytes and counts and all timing
changes within 2% of the preceding revision.
