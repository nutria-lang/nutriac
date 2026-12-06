# Parameter slots: before and after

The [sort benchmark](README.md) made 14,312 comparator calls per operation.
In a CPU profile on the baseline, the comparator accounted for about 93%
of samples under the sorter. In a separate full allocation profile,
constructing the per-call parameter map and populating it accounted for
about 78% of allocated bytes.

This change records parameter indices once per function, stores the first
four argument values in the call frame, and uses an overflow slice for
additional arguments. Rebinding a parameter remains local to the call;
collections passed as arguments still share their contents. The sorting
algorithm, comparator contract, and execution limits do not change.

## Matched benchmark trial

Baseline: [622ac7a](https://github.com/nutria-lang/nutriac/commit/622ac7ab31dbf6c74e9ea509f94a5bd2cc8064d1).
Candidate: this fixed-slot change. Both test binaries were built with Go
1.27.4 on the same Apple M1 Mac, CGO disabled and GOMAXPROCS=1. Seven
paired 180 ms target samples were run with the order reversed in every
other pair. No profiler was enabled during measurement.

| Workload | Baseline median | Candidate median | Baseline B/op | Candidate B/op |
| --- | ---: | ---: | ---: | ---: |
| Parse three sales-report files | 24.02 µs | 23.60 µs | 52,480 | 52,480 |
| Interpreter loop and 1,000 calls | 609.23 µs | 531.95 µs | 717,264 | 381,216 |
| Count 1,001 distinct words | 702.49 µs | 688.03 µs | 586,616 | 586,280 |
| Rank 1,024 rows | 11.53 ms | 9.64 ms | 6,087,248 | 1,278,080 |
| Run sales report | 161.23 µs | 162.59 µs | 79,748 | 79,588 |

Sort time fell 16%, with 79% fewer bytes and 25% fewer objects allocated
(114,506 to 85,880 allocations/op). The loop time fell 13%. The observed
time ranges for those two workloads did not overlap. The other time ranges
overlapped; those points do not establish a performance change. These
are workload-specific observations, not CI thresholds.
