# Failure discovery prototype (#120)

Apple M1, Go 1.27.4, five 150 ms benchmark samples per workload, medians.
Baseline: merged main `91e6d0643c703489175e1df03388c440a99086fa`.
The new benchmark harness was copied unchanged to a disposable baseline
archive. Both revisions use identical programs, options and expected
outcomes. Time variance prevents claims of small throughput improvements.

## Discovery costs

| Workload | Before | Prototype | B/op before → after | Allocations before → after |
|---|---:|---:|---:|---:|
| Inspect, 20-function chain | 110.45 µs | 159.65 µs | 129,904 → 256,273 | 1,219 → 1,694 |
| Inspect, 200-function chain | 702.10 µs | 1,168.39 µs | 1,445,410 → 2,655,224 | 10,797 → 15,072 |
| Inspect, 1,000-function chain | 4.080 ms | 7.175 ms | 8,349,977 → 14,728,409 | 53,234 → 74,327 |
| Check, 1,000-function chain | 2.856 ms | 2.867 ms | 7,376,201 → 7,376,212 | 46,187 → 46,187 |
| Native-heavy inspect + JSON, 20 functions | 254.84 µs | 600.35 µs | 338,602 → 883,939 | 3,334 → 4,064 |
| Native-heavy inspect + JSON, 200 functions | 2.395 ms | 5.984 ms | 4,135,461 → 11,145,981 | 31,293 → 37,460 |
| Prepared compile, synthetic verifier | 48.39 µs | 96.89 µs | 62,369 → 124,470 | 702 → 846 |

The native-heavy synthetic report repeats parse, read, and custom Result
sites through a chain; JSON grows from 2,886 to 53,599 bytes at 20 functions
and from 26,490 to 475,331 bytes at 200. This is actual serialized report
size, not context tokens or peak resident memory. Bounded per-function
witnesses make it useful for investigation but significantly increase
output; compact/shared witnesses or a targeted entry-only projection are
options, not a reason to remove evidence silently. The entry-only prototype is measured below.

## Runtime parity

| Pinned workload | Before | Prototype | Allocations (both) | Exact billed steps (both) |
|---|---:|---:|---:|---:|
| Regular policy transition | 1.579 µs | 1.586 µs | 8 | 102 |
| Regular policy 4,096 transitions, linked | 10.307 ms | 10.321 ms | 57,790 | 496,003 |
| Regular policy 4,096, end-to-end | 11.518 ms | 11.475 ms | 74,829 | 496,011 |
| Prepared synthetic verifier Run | 2.543 µs | 2.572 µs | 40 | 61 |
| Prepared nested adapter Run | 3.120 µs | 3.222 µs | 80 | 79 |
| Prepared pinned Step Run | 7.550 µs | 7.615 µs | 104 | 222 |
| Prepared pinned 4,096 Run | 10.556 ms | 10.818 ms | 57,797 | 496,005 |
| Prepared pinned Step Replay | 8.325 µs | 8.530 µs | 106 | 222 |

All matched replay counters and logical receipt sizes are unchanged; replay
invokes zero live callbacks. Ordinary checked/runtime paths have no new
failure-report allocations. The timings support measuring discovery and
execution separately, not a claimed runtime speedup or exact latency proof.

## Release size (Go deterministic gzip, pre-approval prototype)

| Target | Regular bytes | Growth vs release baseline | Accelerated bytes | Growth |
|---|---:|---:|---:|---:|
| darwin-amd64 | 3,779,840 | 8.35% | 3,825,282 | 9.65% |
| darwin-arm64 | 3,491,248 | **8.92%** | 3,530,930 | **10.15%** |
| linux-amd64 | 3,731,748 | 8.40% | 3,772,794 | 9.59% |
| linux-arm64 | 3,379,072 | **8.75%** | 3,415,226 | **9.91%** |

Four ARM64 gates exceeded the previous 8.5% regular / 9.8% accelerated
caps. The maintainer approved 9.0% / 10.2% with the baseline unchanged.
These figures were measured prior to the signed PR commit; the exact
signed-head size checks and CI use the new caps. Further discovery-output
optimization is future work; no runtime feature graduation is implied.


## Reviewed correctness and entry projection follow-up

Same machine/toolchain, five 150 ms samples, median per stage, native-heavy
chain from the existing benchmark. Corrected baseline is PR head fb5d007
plus five review fixes (resolved alias arity, implicit Result discard,
indexed compound arithmetic, runner-specific diagnostics, callback call
sites). Identical default JSON after internal optimizations. Compare
scoped changes cumulatively, not against a different workload.

| Functions | Stage | Time | B/op | Allocations/op | JSON bytes |
|---:|---|---:|---:|---:|---:|
| 20 | Corrected full | 672.08 µs | 852,293 | 4,062 | 50,623 |
| 20 | Preallocated full | 656.38 µs | 768,368 | 3,914 | 50,623 |
| 20 | + Native contract cache | 624.36 µs | 759,645 | 3,863 | 50,623 |
| 20 | Final full (compact category lookup) | 661.19 µs | 754,136 | 3,863 | 50,623 |
| 20 | Final entry-only | 458.29 µs | 605,418 | 3,659 | 3,414 |
| 200 | Corrected full | 6.723 ms | 10,908,359 | 37,458 | 449,031 |
| 200 | Preallocated full | 6.615 ms | 10,142,926 | 36,051 | 449,031 |
| 200 | + Native contract cache | 6.556 ms | 10,131,763 | 35,987 | 449,031 |
| 200 | Final full (compact category lookup) | 6.804 ms | 10,131,773 | 35,987 | 449,031 |
| 200 | Final entry-only | 4.576 ms | 6,676,492 | 33,965 | 3,414 |

The entry-only output is 99.24% smaller on 200 functions and preserves
the exact entry summary. The full graph still propagates bounded
witnesses, so analysis memory is not proportional solely to the exported
entry. Preallocation accounts for the majority of the full-report
allocation savings; cache savings are modest. Small timing differences
are not reliable speedup claims. Compact exact code groups are used in
the final variant to fit the existing binary-size caps; the full report
latency is effectively unchanged from the corrected baseline.

Cold CLI process comparison (21 interleaved fresh invocations per
variant; filesystem/toolchain caches warm, process contract cache cold):

| Functions | Corrected full | Final full | Final entry-only |
|---:|---:|---:|---:|
| 20 | 7.75 ms | 8.10 ms | 7.78 ms |
| 200 | 14.14 ms | 14.23 ms | 12.07 ms |

Full CLI outputs matched byte-for-byte; the entry-only entry object was
identical. CLI encoding appends one newline (449,032 vs 3,415 bytes at
200 functions). No token-count, peak resident memory, or runtime
execution speedup inference. No user program is executed during discovery.

Local final (uncommitted prototype, Go deterministic gzip) gates:

| Target | Regular | Accelerated |
|---|---:|---:|
| darwin-amd64 | 3,782,372 (+8.42%) | 3,825,964 (+9.67%) |
| darwin-arm64 | 3,492,798 (+8.96%) | 3,531,229 (+10.16%) |
| linux-amd64 | 3,733,402 (+8.44%) | 3,774,487 (+9.64%) |
| linux-arm64 | 3,379,547 (+8.76%) | 3,416,840 (+9.96%) |

All eight pass the approved 9.0% / 10.2% caps with unchanged baselines.
The Darwin ARM64 headroom is only 1,153 / 1,187 bytes: verify again on
the exact signed revision before publishing.

Matched follow-up runtime and prepared-compile medians (same five-sample
method):

| Workload | Corrected | Final | Allocations before → after | Billed steps |
|---|---:|---:|---:|---:|
| Regular policy Step | 1.608 µs | 1.582 µs | 8 → 8 | 102 both |
| Regular linked 4,096 transitions | 10.485 ms | 10.322 ms | 57,790 → 57,790 | 496,003 both |
| Prepared synthetic verifier compile | 97.75 µs | 86.92 µs | 861 → 815 | Not execution |

Prepared compile allocated 124,666 → 112,555 B/op; no warm-runtime
improvement is claimed from the small timing differences. Existing
checking and execution behavior are unchanged.
