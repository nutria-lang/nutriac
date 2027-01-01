# Full native contract coverage (#117)

Local measurements, Apple M1, Go 1.27.4, baseline main `15bae2c`.
The only release-code change is documentation generation/lookup; no guest
evaluation, checker or metering semantics changed. Source catalog coverage:
34/115 → 115/115; regular and accelerated installed coverage: 20/101 → 101/101.
The v0.59.0 per-export compatibility fingerprints validate all 115 legacy
metadata rows and the original 34 contracts.

## Encoding and release size

Existing inline JSON versus a prototype sharing standard contract tails:
Darwin ARM64 regular 3,476,044 → 3,475,932 compressed bytes; accelerated
3,517,513 → 3,517,828. The added packing code and document materialization
do not justify the mixed result. Retain the simpler inline layout.
Final measurements with the same release-size checker:

| Profile | Target | Gzip bytes | Growth | Existing gate |
|---|---|---:|---:|---|
| Regular | darwin-amd64 | 3,763,028 | 7.87% | Pass |
| Regular | darwin-arm64 | 3,476,079 | 8.44% | Fail by 1,361 bytes |
| Regular | linux-amd64 | 3,711,909 | 7.82% | Pass |
| Regular | linux-arm64 | 3,361,777 | 8.19% | Pass |
| Accelerated | darwin-amd64 | 3,809,251 | 9.19% | Pass |
| Accelerated | darwin-arm64 | 3,517,604 | 9.74% | Fail by 1,215 bytes |
| Accelerated | linux-amd64 | 3,752,838 | 9.01% | Pass |
| Accelerated | linux-arm64 | 3,397,748 | 9.35% | Pass |

Both failures were in the compressed ARM64 Darwin payload against the prior
8.4% / 9.7% limits. The maintainer subsequently approved 8.5% / 9.8% for
this change, retaining the fixed baselines.

## Runtime and discovery cost

`GOMAXPROCS=1 go test ./compiler -run '^$' -bench 'BenchmarkNative(DescriptorDoc|ContractCheck)$' -benchmem -count=5 -benchtime=100ms`.
Medians of five runs per checkout, not interleaved. Timings are indicative,
not a throughput claim; allocations are directly observed. The checker
workload checks 500 paired JSON/Result calls.

| Workload | Before µs | After µs | Before B/op | After B/op | Before allocs | After allocs |
|---|---:|---:|---:|---:|---:|---:|
| Check | 4403 | 3984 | 6,597,236 | 6,597,233 | 49,682 | 49,682 |
| Doc text.TryLoad | 6.40 | 7.61 | 4,568 | 4,568 | 38 | 38 |
| Doc math.Min | 6.56 | 7.66 | 3,312 | 3,312 | 53 | 53 |
| Doc text.Split | 6.14 | 7.22 | 3,968 | 3,968 | 39 | 39 |
| Doc io/text | 63.20 | 86.20 | 26,321 | 46,482 | 311 | 335 |
| Doc math | 31.40 | 43.04 | 11,438 | 19,630 | 173 | 185 |
| Doc json.TryLoad | 4.92 | 5.42 | 2,744 | 2,744 | 23 | 23 |
| Doc json | 13.89 | 15.52 | 9,080 | 9,080 | 68 | 68 |
| Doc result | 19.96 | 18.45 | 9,824 | 9,824 | 83 | 83 |
| Doc overview | 23.12 | 25.42 | 5,160 | 5,160 | 26 | 26 |
| Doc list.Map | 6.31 | 5.27 | 3,512 | 3,512 | 34 | 34 |

Whole package documentation now returns substantially more JSON, so it
allocates more; old individually enriched queries retain the same
allocations. The checker retains the same allocation count.
Full regular and accelerated Go tests, targeted JSONPath, typed JSON and
isolated typed-loop profiles, descriptor race tests and JS/WASM descriptor
tests passed; a WASI test binary compiled. CI remains the final release gate.
