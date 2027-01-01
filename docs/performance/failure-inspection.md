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
possible future work, not a reason to remove evidence silently.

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
