# Native descriptor expansion (#117)

Baseline: main `23af40c2b04e71960d16304e01ede18ce3f1cbd7`.
Apple Silicon macOS, Go 1.27.4. All candidate variants describe the same 34
enriched exports (7 on baseline). No evaluator or checker rules change.

## Encoding alternatives

Exploratory dirty-build Darwin ARM64 payloads using Go gzip BestCompression
(the release gate measurement, without archive headers):

| Representation, 34 contracts | Regular bytes | Accelerated bytes |
| --- | ---: | ---: |
| Inline pre-encoded JSON | 3,474,373 | 3,515,723 |
| Interned JSON facets, fixed-width references | 3,474,488 | 3,516,230 |
| Whole-contract pool, fixed-width references | 3,474,566 | 3,516,211 |

Neither pool improves compressed size. The whole-contract pool avoided copying
long doc rows, but the same benefit is possible without changing storage:
split the signature before prefixing it. Retain inline JSON with that lookup
optimization. This is a local encoding experiment, not a claim that the entire
115-export catalog fits. The final candidate must pass all eight ordinary gates.

## Paired measurements

Five alternating baseline/final samples, 90 ms Go benchmarks, medians. CLI
startup is the median of 30 alternating processes running the unchanged
Hello World fixture; warm caches, not an OS cold boot. Discovery uses
`Document` followed by JSON marshal. Enriched JSON/Result outputs are larger
and are not equivalent to old payloads.

| Workload | Main time | Candidate time | Main B/op | Candidate B/op | Allocations main → candidate |
| --- | ---: | ---: | ---: | ---: | ---: |
| Native contract checker (500 pairs of calls) | 2,992.85 µs | 2,872.27 µs | 6,597,524 | 6,597,287 | 49,682 → 49,682 |
| EvalLoopCalls | 181.76 µs | 174.29 µs | 20,856 | 20,856 | 2,605 → 2,605 |
| Hello CLI startup | 5.612 ms | 5.614 ms | — | — | — |
| text.TryLoad | 6.080 µs | 6.500 µs | 5,319 | 4,573 | 38 → 38 |
| math.Min | 6.049 µs | 6.490 µs | 3,692 | 3,315 | 53 → 53 |
| list.Map | 4.365 µs | 4.540 µs | 3,843 | 3,516 | 34 → 34 |
| json.TryLoad | 3.599 µs | 4.657 µs | 1,713 | 2,748 | 22 → 23 |
| json package | 9.067 µs | 12.731 µs | 4,632 | 9,041 | 63 → 68 |
| result package | 11.635 µs | 15.979 µs | 5,813 | 9,859 | 77 → 83 |

The first two timings are ordinary-workload observations, not evidence of a
new execution optimization. Allocation counts are unchanged. Discovery
adds useful metadata and incurs extra work; comparable previously enriched
queries use less memory due to the narrower signature-copy path. Latency
variation for unchanged results is small in absolute terms; no throughput
improvement is claimed.

Reproduce from compiler directory with
`go test -run '^$' -bench 'BenchmarkNativeDescriptorDoc|BenchmarkNativeContractCheck' -benchmem -count=5 -benchtime=90ms`.
Use the same benchmark source on the baseline when comparing newly added
rows. Agent repair loops, schema/inspection interoperability and full
catalog migration remain separate work.
