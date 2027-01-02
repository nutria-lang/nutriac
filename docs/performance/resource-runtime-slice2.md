# Prepared runtime resource accounting: local experimental evidence

Apple M1, Darwin arm64, Go 1.27.4. Baseline main
`ad181af37aa0a78ac27e2220890a24e889f36a10` and local prototype,
same Go benchmark file, three 300 ms samples (medians). Warm prepared
invocations only; compilation outside timed region. The pinned policy
case is CostBatch(64); logical results and successful-run step stats
must match the ordinary invocation. Flat JSON uses a reference fallback
for metering rather than relying on unverified flat-producer parity.

## Ordinary control and metered invocation

| Workload | Before ns/op | Prototype, runtime tag off ns/op | Tagged ordinary Run ns/op | Metered ns/op | Ordinary B / allocs | Metered B / allocs | List slots / external attempts |
|---|---:|---:|---:|---:|---:|---:|---:|
| Scalar transition | 369.9 | 348.0 | 348.5 | 430.2 | 864 / 4 | 984 / 6 | 0 / 0 |
| Duplicate 64 | 14,213 | 13,217 | 13,486 | 15,162 | 12,192 / 26 | 12,312 / 28 | 128 / 0 |
| Flat JSON 64 | 4,112 | 4,143 | 3,897 | 7,018 | 6,138 / 15 | 9,304 / 97 | 64 / 0 |
| Recursive Fib(10) | 32,777 | 32,907 | 33,652 | 33,844 | 3,168 / 5 | 3,288 / 7 | 0 / 0 |
| Policy CostBatch(64) | 183,292 | 184,798 | 194,979 | 195,958 | 80,536 / 1,094 | 81,912 / 1,109 | 19 / 0 |

Ordinary allocation counts and allocated bytes unchanged across the three
ordinary configurations. Timings are small samples on a shared laptop:
some controls are faster, some slower. Tagged ordinary policy time is
about 6.4% above the pre-feature median; **zero ordinary-execution
overhead is not established as a graduation result**. No speed claim
is made for the untagged prototype. Metered execution pays for exact
admission, usage and the audited reference fallback.

Earlier implementation of per-call native wrapper lookup created one
canonical string for every cached Append: Duplicate(64) metered
21,378 ns and 160 allocations. Caching by module/export, retaining the
audited cached Append/Add dispatch, and lazily allocating meter maps
reduced those medians to 15,162 ns and 28 allocations. Policy metered
allocations dropped from 1,235 to 1,109. Successful execution remains
exactly the same number of billed steps.

## Untagged ordinary interpreter control

| Existing benchmark | Before ns/op | Runtime-disabled prototype ns/op | Before B/op / allocs | After B/op / allocs |
|---|---:|---:|---:|---:|
| EvalLoopCalls | 172,428 | 172,644 | 20,856 / 2,605 | 20,856 / 2,605 |
| EvalWordCount1001 | 271,296 | 271,949 | 195,576 / 35 | 195,577 / 35 |
| EvalReviewPolicyStep | 1,592 | 1,619 | 392 / 8 | 392 / 8 |

These medians show no added allocation and no large observed slowdown
in the sampled ordinary interpreter. They do not establish statistical
equivalence or guarantee zero overhead on every workload/platform.

Reproduction for prepared and metered paths (same benchmark file on the
baseline and current revision):
```sh
go test -tags nutria_experimental_prepared_program ./compiler -run '^$' -bench '^BenchmarkResourceRuntimeOrdinary$' -benchtime=300ms -count=3
go test -tags 'nutria_experimental_prepared_program nutria_experimental_resource_runtime' ./compiler -run '^$' -bench '^BenchmarkResourceRuntime(Ordinary|Metered)$' -benchtime=300ms -count=3
go test ./compiler -run '^$' -bench '^BenchmarkNutria$/(EvalLoopCalls|EvalReviewPolicyStep|EvalWordCount1001)$' -benchtime=300ms -count=3
```

Measurements are cumulative Go allocation bytes and operational timing,
not logical resource units or peak memory. The runtime usage is checked
with independent execution fixtures for exact limits, denied attempts,
host-response preflight, reference dispatch, aliasing and concurrency.

## Compatibility and local release size gates

Regular and combined experimental full suites, focused runtime/static
race tests, Go 1.21.13 and 1.26.2 focused tests, Node JS/WASM and actual
Wasmtime/WASI focused tests passed. All eight release gzip size gates
passed on the local prototype (unchanged 9.0% regular / 10.2% accelerated caps):

| Target | Regular bytes | Regular change | Accelerated bytes | Accelerated change |
|---|---:|---:|---:|---:|
| Darwin amd64 | 3,784,546 | +8.49% | 3,828,355 | +9.74% |
| Darwin arm64 | 3,493,513 | +8.99% | 3,531,680 | +10.18% |
| Linux amd64 | 3,734,944 | +8.49% | 3,776,268 | +9.69% |
| Linux arm64 | 3,381,520 | +8.82% | 3,418,813 | +10.02% |

These are local dirty-tree measurements, not signed-release sizes.
Darwin arm64 retains only 438 regular / 736 accelerated bytes of
headroom; repeat the gates on an exact signed commit before publication.

## Raw samples


### final-before

```text
goos: darwin
goarch: arm64
pkg: github.com/nutria-lang/nutriac/compiler
cpu: Apple M1
BenchmarkResourceRuntimeOrdinary/scalar-8         	  864151	       370.7 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/scalar-8         	  954590	       369.9 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/scalar-8         	  978415	       367.8 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   21836	     14213 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   26622	     13525 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   26727	     15352 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   83862	      4112 ns/op	    6139 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   88687	      4148 ns/op	    6138 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   82977	      3896 ns/op	    6138 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     32757 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     32777 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     32854 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1868	    183292 ns/op	   80536 B/op	    1094 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1942	    182992 ns/op	   80539 B/op	    1094 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1984	    185274 ns/op	   80536 B/op	    1094 allocs/op
PASS
ok  	github.com/nutria-lang/nutriac/compiler	9.855s
```

### final-disabled

```text
goos: darwin
goarch: arm64
pkg: github.com/nutria-lang/nutriac/compiler
cpu: Apple M1
BenchmarkResourceRuntimeOrdinary/scalar-8         	  925141	       346.3 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/scalar-8         	 1000000	       353.6 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/scalar-8         	  984536	       348.0 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   27344	     13164 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   26974	     13223 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   27147	     13217 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   88792	      4113 ns/op	    6138 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   91141	      4212 ns/op	    6138 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   82178	      4143 ns/op	    6139 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     32863 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     32977 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     32907 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1905	    186717 ns/op	   80536 B/op	    1094 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1906	    184798 ns/op	   80536 B/op	    1094 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1959	    183978 ns/op	   80536 B/op	    1094 allocs/op
PASS
ok  	github.com/nutria-lang/nutriac/compiler	6.301s
```

### final-enabled

```text
goos: darwin
goarch: arm64
pkg: github.com/nutria-lang/nutriac/compiler
cpu: Apple M1
BenchmarkResourceRuntimeOrdinary/scalar-8         	  913380	       348.1 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/scalar-8         	 1000000	       348.5 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/scalar-8         	 1000000	       349.8 ns/op	     864 B/op	       4 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   25912	     13702 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   27243	     13486 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/collection64-8   	   27303	     13247 ns/op	   12192 B/op	      26 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   92286	      3900 ns/op	    6138 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   91857	      3897 ns/op	    6138 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/flatJSON64-8     	   93330	      3891 ns/op	    6138 B/op	      15 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     33652 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     33631 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/recursive-8      	   10000	     33924 ns/op	    3168 B/op	       5 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1861	    189864 ns/op	   80542 B/op	    1094 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1910	    195005 ns/op	   80536 B/op	    1094 allocs/op
BenchmarkResourceRuntimeOrdinary/policyBatch64-8  	    1780	    194979 ns/op	   80536 B/op	    1094 allocs/op
BenchmarkResourceRuntimeMetered/scalar-8          	  838452	       428.9 ns/op	         0 external/op	         0 list-slots/op	     984 B/op	       6 allocs/op
BenchmarkResourceRuntimeMetered/scalar-8          	  846062	       430.2 ns/op	         0 external/op	         0 list-slots/op	     984 B/op	       6 allocs/op
BenchmarkResourceRuntimeMetered/scalar-8          	  876356	       432.6 ns/op	         0 external/op	         0 list-slots/op	     984 B/op	       6 allocs/op
BenchmarkResourceRuntimeMetered/collection64-8    	   23731	     15056 ns/op	         0 external/op	       128.0 list-slots/op	   12312 B/op	      28 allocs/op
BenchmarkResourceRuntimeMetered/collection64-8    	   23620	     15162 ns/op	         0 external/op	       128.0 list-slots/op	   12312 B/op	      28 allocs/op
BenchmarkResourceRuntimeMetered/collection64-8    	   23812	     16040 ns/op	         0 external/op	       128.0 list-slots/op	   12312 B/op	      28 allocs/op
BenchmarkResourceRuntimeMetered/flatJSON64-8      	   50805	      6998 ns/op	         0 external/op	        64.00 list-slots/op	    9304 B/op	      97 allocs/op
BenchmarkResourceRuntimeMetered/flatJSON64-8      	   51296	      7018 ns/op	         0 external/op	        64.00 list-slots/op	    9304 B/op	      97 allocs/op
BenchmarkResourceRuntimeMetered/flatJSON64-8      	   51829	      7091 ns/op	         0 external/op	        64.00 list-slots/op	    9304 B/op	      97 allocs/op
BenchmarkResourceRuntimeMetered/recursive-8       	   10000	     33844 ns/op	         0 external/op	         0 list-slots/op	    3288 B/op	       7 allocs/op
BenchmarkResourceRuntimeMetered/recursive-8       	   10000	     33993 ns/op	         0 external/op	         0 list-slots/op	    3288 B/op	       7 allocs/op
BenchmarkResourceRuntimeMetered/recursive-8       	   10000	     33671 ns/op	         0 external/op	         0 list-slots/op	    3288 B/op	       7 allocs/op
BenchmarkResourceRuntimeMetered/policyBatch64-8   	    1819	    195694 ns/op	         0 external/op	        19.00 list-slots/op	   81912 B/op	    1109 allocs/op
BenchmarkResourceRuntimeMetered/policyBatch64-8   	    1828	    195958 ns/op	         0 external/op	        19.00 list-slots/op	   81913 B/op	    1109 allocs/op
BenchmarkResourceRuntimeMetered/policyBatch64-8   	    1846	    197174 ns/op	         0 external/op	        19.00 list-slots/op	   81912 B/op	    1109 allocs/op
PASS
ok  	github.com/nutria-lang/nutriac/compiler	12.480s
```

### regular-before

```text
goos: darwin
goarch: arm64
pkg: github.com/nutria-lang/nutriac/compiler
cpu: Apple M1
BenchmarkNutria/EvalLoopCalls-8         	    2000	    172404 ns/op	   20856 B/op	    2605 allocs/op
BenchmarkNutria/EvalLoopCalls-8         	    2098	    172428 ns/op	   20856 B/op	    2605 allocs/op
BenchmarkNutria/EvalLoopCalls-8         	    2091	    172448 ns/op	   20856 B/op	    2605 allocs/op
BenchmarkNutria/EvalWordCount1001-8     	    1335	    271417 ns/op	  195581 B/op	      35 allocs/op
BenchmarkNutria/EvalWordCount1001-8     	    1332	    271033 ns/op	  195576 B/op	      35 allocs/op
BenchmarkNutria/EvalWordCount1001-8     	    1338	    271296 ns/op	  195576 B/op	      35 allocs/op
BenchmarkNutria/EvalReviewPolicyStep-8  	  225903	      1590 ns/op	       102.0 steps/op	         1.000 transitions/op	     392 B/op	       8 allocs/op
BenchmarkNutria/EvalReviewPolicyStep-8  	  222585	      1592 ns/op	       102.0 steps/op	         1.000 transitions/op	     392 B/op	       8 allocs/op
BenchmarkNutria/EvalReviewPolicyStep-8  	  226009	      1598 ns/op	       102.0 steps/op	         1.000 transitions/op	     392 B/op	       8 allocs/op
PASS
ok  	github.com/nutria-lang/nutriac/compiler	3.938s
```

### regular-after

```text
goos: darwin
goarch: arm64
pkg: github.com/nutria-lang/nutriac/compiler
cpu: Apple M1
BenchmarkNutria/EvalLoopCalls-8         	    1989	    172644 ns/op	   20856 B/op	    2605 allocs/op
BenchmarkNutria/EvalLoopCalls-8         	    2101	    173921 ns/op	   20856 B/op	    2605 allocs/op
BenchmarkNutria/EvalLoopCalls-8         	    2089	    172210 ns/op	   20856 B/op	    2605 allocs/op
BenchmarkNutria/EvalWordCount1001-8     	    1322	    271375 ns/op	  195581 B/op	      35 allocs/op
BenchmarkNutria/EvalWordCount1001-8     	    1329	    271949 ns/op	  195577 B/op	      35 allocs/op
BenchmarkNutria/EvalWordCount1001-8     	    1306	    280587 ns/op	  195577 B/op	      35 allocs/op
BenchmarkNutria/EvalReviewPolicyStep-8  	  224151	      1609 ns/op	       102.0 steps/op	         1.000 transitions/op	     392 B/op	       8 allocs/op
BenchmarkNutria/EvalReviewPolicyStep-8  	  220629	      1645 ns/op	       102.0 steps/op	         1.000 transitions/op	     392 B/op	       8 allocs/op
BenchmarkNutria/EvalReviewPolicyStep-8  	  220648	      1619 ns/op	       102.0 steps/op	         1.000 transitions/op	     392 B/op	       8 allocs/op
PASS
ok  	github.com/nutria-lang/nutriac/compiler	3.947s
```
