# Prepared-program replay: matched local experiment (#122)

**Experimental, not graduated.** [ADR 0060](../adr/0060-prepared-program-replay.md).
The base was merged main `1e87f64045cdc9aff1cb361ba11d0300c838ba35`.
Post-self-review measurements on Apple M1 (darwin/arm64, Go 1.27.4), five 300 ms benchmark
samples per row, warm compiled programs, same inputs and checked outcomes.
Timing groups were sequential, not interleaved. No model/network latency
was included; the synthetic verification callback returns an in-memory
String. The ordinary Run path captures equivalent stdout when present.
Compile, fixture construction, and parity check are outside the timer.

## Warm execution

| Workload | Mode | Median | Range | Allocations/op | Allocated B/op | Logical receipt B | Billed steps | Billed host calls | Live callbacks |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Synthetic verifier (two typed reads) | Run | 2.557 µs | 2.489–2.634 µs | 40 | 4,818 | — | 61 | 2 | 2 |
| | Record | 4.236 µs | 3.946–4.858 µs | 88 | 7,275 | 797 | 61 | 2 | 2 |
| | Replay | 2.940 µs | 2.910–3.024 µs | 56 | 5,778 | 797 | 61 | 2 | 0 |
| Pinned #125 representative typed Step | Run | 7.487 µs | 7.398–7.771 µs | 104 | 7,736 | — | 222 | 0 | 0 |
| | Record | 11.598 µs | 11.574–11.639 µs | 227 | 12,925 | 1,595 | 222 | 0 | 0 |
| | Replay | 8.310 µs | 8.252–8.582 µs | 109 | 8,096 | 1,595 | 222 | 0 | 0 |
| Pinned #125 CostBatch (4,096 transitions) | Run | 10.563 ms | 10.530–10.599 ms | 57,797 | 3,924,609 | — | 496,005 | 0 | 0 |
| | Record | 10.532 ms | 10.518–10.559 ms | 57,807 | 3,925,389 | 256 | 496,005 | 0 | 0 |
| | Replay | 10.543 ms | 10.513–10.613 ms | 57,802 | 3,924,971 | 256 | 496,005 | 0 | 0 |

The receipt footprint is the bounded **logical capture** meter, not total
physical retained heap or serialized wire size. Replay keeps historical
billed host calls (so accounting is identical) but performs zero real host
callbacks. The real callback count is checked independently in tests.

A single synthetic invocation adds about 1.68 µs for recording and 0.38 µs
for replay versus the matched plain Run. A single typed Step adds about
4.11 µs and 0.82 µs respectively. The batch ranges overlap; no throughput
claim for the batch is justified. Allocation increases are intentional
ownership and exact matching work. In the batch they are approximately
780 B/10 allocations for recording and 362 B/5 allocations for replay.
The actual benefit of replaying instead of invoking real expensive adapters
is not measured here. The pinned Step result and all 19 frozen accept/reject
cases were checked against independent expected state/action or failure
codes. The pinned CostBatch result is 4,096; its 496,005 steps include the
prepared typed boundary.

### Ordinary prepared dispatch, before/after

Existing `BenchmarkProgramHostDispatch/WarmCompiled`, two callbacks, same
fixture and 5 non-interleaved samples: base median 4.231 µs (3.595–4.516),
prototype median 3.645 µs (3.620–3.754). Both allocate 8,192 B/78 allocations.
The ranges overlap, so do not claim a speedup. No allocation regression
on the legacy Run API was observed.

## Size and correctness gates

All four regular and four accelerated stripped executables were
**byte-identical** versus base when built with the same trimpath and
`-buildvcs=false` flags (isolates code from changing VCS metadata). All
eight standard release compressed-size gates also passed using the
repository scripts and existing 8.5% / 9.8% caps. No new runtime code is
included in the regular or accelerated profile.

| Target | Regular gzip bytes | Accelerated gzip bytes |
| --- | ---: | ---: |
| darwin/amd64 | 3,763,153 | 3,809,342 |
| darwin/arm64 | 3,476,205 | 3,517,642 |
| linux/amd64 | 3,712,147 | 3,752,927 |
| linux/arm64 | 3,361,813 | 3,397,716 |

Native regular, prepared and combined experimental full suites passed.
Focused tests passed under the CI Go 1.21.13 and Go 1.26.2 versions,
Go race detector, JS/WASM, and actual Wasmtime 52.0.1 WASI. Prepared vet
passed. CI lanes are added for these focused tests; this is local evidence,
not CI approval. No default release or new syntax.

Self-review found a nested capture-budget reservation gap: backing slots of outer siblings were not counted before deeper allocation. The regression now checks that the inner backing array is rejected before child copying. A separate mutation test verifies that overflowing divergent replay output produces a replay mismatch and no output. Cumulative host-return exhaustion and recording stdout overflow have focused witnesses.

## Reproduce

```sh
go test -tags nutria_experimental_prepared_program ./compiler . -run '^TestProgramReplay' -count=1
go test -race -tags nutria_experimental_prepared_program ./compiler . -run '^TestProgramReplay' -count=1
go test -tags nutria_experimental_prepared_program ./compiler -run '^$' \
  -bench '^BenchmarkProgramReplay$' -benchtime=300ms -count=5 -benchmem
go test -tags nutria_experimental_prepared_program ./compiler -run '^$' \
  -bench '^BenchmarkProgramHostDispatch/WarmCompiled$' -benchtime=300ms -count=5 -benchmem
```

Replay remains process-local/read-only adapter only. Portable receipts,
durable workflows, exact cross-version build identity, capture of writes,
secret redaction and signing are subsequent design decisions.

## PR #204 review follow-up

Five 200 ms warm samples on the same M1/Go 1.27.4. Baseline signed
`70e92a5` was copied to an isolated checkout and **only its benchmark
harness** was updated to the same actual callback counters and nested
host-record case. The baseline and revised groups ran sequentially
(rather than interleaved). Time medians do not by themselves prove small
throughput differences.

| Workload / mode | Before → after time | Allocations/op | Allocated B/op | Steps (both) | Live callbacks (both) |
| --- | ---: | ---: | ---: | ---: | ---: |
| Synthetic Run | 2.464 → 2.504 µs | 40 → 40 | 4,818 → 4,818 | 61 | 2 |
| Synthetic Record | 3.923 → 3.941 µs | 88 → 86 | 7,275 → 7,307 | 61 | 2 |
| Synthetic Replay | 2.867 → 2.812 µs | 56 → 53 | 5,778 → 5,666 | 61 | 0 |
| Nested adapter Run | 3.016 → 3.050 µs | 80 → 80 | 8,304 → 8,304 | 79 | 2 |
| Nested adapter Record | 6.495 → 6.403 µs | 192 → 174 | 15,656 → 14,200 | 79 | 2 |
| Nested adapter Replay | 4.227 → 3.782 µs | 116 → 97 | 10,808 → 9,226 | 79 | 0 |
| Pinned Step Run | 7.253 → 7.273 µs | 104 → 104 | 7,736 → 7,736 | 222 | 0 |
| Pinned Step Record | 11.343 → 11.808 µs | 227 → 224 | 12,925 → 12,760 | 222 | 0 |
| Pinned Step Replay | 8.070 → 7.945 µs | 109 → 106 | 8,096 → 7,920 | 222 | 0 |
| Pinned batch Run | 10.712 → 10.495 ms | 57,797 → 57,797 | 3,924,601 → 3,924,605 | 496,005 | 0 |
| Pinned batch Record | 10.473 → 10.506 ms | 57,807 → 57,804 | 3,925,383 → 3,925,211 | 496,005 | 0 |
| Pinned batch Replay | 10.444 → 10.520 ms | 57,802 → 57,799 | 3,924,965 → 3,924,805 | 496,005 | 0 |

The nested adapter case makes two calls, each involving a typed Box
containing a list of Item records with a list of String labels. Reusing
validated grant arguments eliminates the redundant third conversion on
the reached-predicate path while preserving a detached receipt, a separate
callback copy, and early-rejection typed argument witnesses. Nested Replay
allocates 19 fewer objects and 1,582 fewer bytes per operation (16% and
15% reductions). Record saves 18 allocations and 1,456 bytes. Step
recording's time median increased; deterministic field sorting is required
for correctness and is intentionally not omitted for speed. The adapter-free
fast path eliminates unnecessary host state; selected-entry dispatch
interposes only reachable approved adapters and has a common deny fallback
for unselected slots. The benchmark now counts real callback invocations via
instrumented bindings and fails if a replay ever invokes one.

A 100-trial witness on the prior head returned both capture-limit and
unsupported-value errors with identical inputs. Sorted reserved fields
and aggregate key-byte preflight now ensure stable error precedence and
partial capture stats while leaving ordered Dict semantics untouched.
All approved fixes preserve steps, historical billed host calls, receipt
contents and regular/accelerated code.
