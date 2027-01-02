# Experimental resource inspection: matched local evidence

Apple M1, Darwin arm64, Go 1.27.4; three samples per workload, 300 ms
benchmark target, same source and build with resource inspection toggled.
Inspect benchmarks generate 20, 200 or 1,000 helper functions with list
literals, loops and Println; Main calls one. Full reports include all
function summaries; entry-only resource analysis visits the selected
entry and its transitive callees after ordinary effect discovery. JSON
serialization is measured separately for report size, not included in
timed inspection. Prepared-program compile uses the pinned review-policy
fixture and two allowed named entries (CostCases, CostBatch). It does
not invoke host operations or time execution.

```sh
go test -tags 'nutria_experimental_resources nutria_experimental_prepared_program' \
  ./compiler -run '^$' -bench '^BenchmarkResourceInspection(Prepared)?$' \
  -benchtime=300ms -count=3
```

Median ns/op, B/op, allocs/op and report bytes:

| Helpers | Inspection | ns/op | B/op | allocs/op | Report bytes |
| ---: | --- | ---: | ---: | ---: | ---: |
| 20 | Effects (full) | 270544 | 351403 | 3288 | 17517 |
| 20 | Effects (entry-only) | 246186 | 331820 | 3147 | 1188 |
| 20 | Resources (full) | 393764 | 421803 | 4038 | 24117 |
| 20 | Resources (entry-only) | 262053 | 354652 | 3225 | 1488 |
| 200 | Effects (full) | 2649011 | 4789506 | 30884 | 156301 |
| 200 | Effects (entry-only) | 2277710 | 4594944 | 29483 | 1188 |
| 200 | Resources (full) | 4246463 | 5459092 | 38126 | 216901 |
| 200 | Resources (entry-only) | 2556495 | 4770555 | 29753 | 1488 |
| 1000 | Effects (full) | 14973082 | 27391835 | 153336 | 775525 |
| 1000 | Effects (entry-only) | 13460932 | 26421354 | 146335 | 1188 |
| 1000 | Resources (full) | 21758767 | 31118242 | 189403 | 1076125 |
| 1000 | Resources (entry-only) | 14261441 | 27669747 | 147430 | 1488 |

| Pinned policy compile | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Ordinary | 1543998 | 2447989 | 18671 |
| InspectResources | 2000674 | 2660994 | 21363 |

In the 200-helper workload the new entry-only report is 1,488 bytes
versus 216,901 bytes for full resource projection. Its median inspection
cost is 2.56 ms versus 2.28 ms for ordinary entry-only inspection. Full
resource inspection adds measurable work; selected-entry projection and
lazy recursive zero-proof avoid unnecessary resource scans. The
prepared policy compilation cost rises from 1.54 to 2.00 ms. These
numbers measure inspection/compilation only; there is no new runtime
meter, and test executions with and without the inspection option
produce identical outputs and billed steps.

See [ADR 0063](../adr/0063-static-resource-discovery.md) for independent
execution oracles and limitations. Size checks are against the unchanged
frozen release baselines; the local working-tree build is not a signed
PR head and its exact sizes must be rechecked before publication.

<details><summary>Raw three-sample results</summary>

```text
goos: darwin
goarch: arm64
pkg: github.com/nutria-lang/nutriac/compiler
cpu: Apple M1
BenchmarkResourceInspection/20/effects-8         	    1298	    270609 ns/op	     17517 report-B	  351403 B/op	    3288 allocs/op
BenchmarkResourceInspection/20/effects-8         	    1362	    270544 ns/op	     17517 report-B	  351403 B/op	    3288 allocs/op
BenchmarkResourceInspection/20/effects-8         	    1356	    269857 ns/op	     17517 report-B	  351404 B/op	    3288 allocs/op
BenchmarkResourceInspection/20/effects_entry-8   	    1485	    246145 ns/op	      1188 report-B	  331819 B/op	    3147 allocs/op
BenchmarkResourceInspection/20/effects_entry-8   	    1496	    246186 ns/op	      1188 report-B	  331820 B/op	    3147 allocs/op
BenchmarkResourceInspection/20/effects_entry-8   	    1450	    335825 ns/op	      1188 report-B	  331821 B/op	    3147 allocs/op
BenchmarkResourceInspection/20/resource_full-8   	     903	    381140 ns/op	     24117 report-B	  421806 B/op	    4038 allocs/op
BenchmarkResourceInspection/20/resource_full-8   	     957	    393764 ns/op	     24117 report-B	  421803 B/op	    4038 allocs/op
BenchmarkResourceInspection/20/resource_full-8   	     895	    398399 ns/op	     24117 report-B	  421803 B/op	    4038 allocs/op
BenchmarkResourceInspection/20/resource_entry-8  	    1372	    262053 ns/op	      1488 report-B	  354656 B/op	    3225 allocs/op
BenchmarkResourceInspection/20/resource_entry-8  	    1380	    264485 ns/op	      1488 report-B	  354652 B/op	    3225 allocs/op
BenchmarkResourceInspection/20/resource_entry-8  	    1430	    255039 ns/op	      1488 report-B	  354652 B/op	    3225 allocs/op
BenchmarkResourceInspection/200/effects-8        	     144	   2632513 ns/op	    156301 report-B	 4789500 B/op	   30884 allocs/op
BenchmarkResourceInspection/200/effects-8        	     135	   2649011 ns/op	    156301 report-B	 4789519 B/op	   30884 allocs/op
BenchmarkResourceInspection/200/effects-8        	     135	   2668921 ns/op	    156301 report-B	 4789506 B/op	   30884 allocs/op
BenchmarkResourceInspection/200/effects_entry-8  	     151	   2424364 ns/op	      1188 report-B	 4594947 B/op	   29483 allocs/op
BenchmarkResourceInspection/200/effects_entry-8  	     150	   2277710 ns/op	      1188 report-B	 4594944 B/op	   29483 allocs/op
BenchmarkResourceInspection/200/effects_entry-8  	     157	   2260187 ns/op	      1188 report-B	 4594931 B/op	   29483 allocs/op
BenchmarkResourceInspection/200/resource_full-8  	     100	   3991647 ns/op	    216901 report-B	 5459092 B/op	   38126 allocs/op
BenchmarkResourceInspection/200/resource_full-8  	      86	   4246463 ns/op	    216901 report-B	 5459082 B/op	   38126 allocs/op
BenchmarkResourceInspection/200/resource_full-8  	      91	   4268062 ns/op	    216901 report-B	 5459097 B/op	   38126 allocs/op
BenchmarkResourceInspection/200/resource_entry-8 	     142	   2582936 ns/op	      1488 report-B	 4770564 B/op	   29753 allocs/op
BenchmarkResourceInspection/200/resource_entry-8 	     141	   2556495 ns/op	      1488 report-B	 4770545 B/op	   29753 allocs/op
BenchmarkResourceInspection/200/resource_entry-8 	     141	   2529757 ns/op	      1488 report-B	 4770555 B/op	   29753 allocs/op
BenchmarkResourceInspection/1000/effects-8       	      24	  14973082 ns/op	    775525 report-B	27391848 B/op	  153336 allocs/op
BenchmarkResourceInspection/1000/effects-8       	      22	  15009547 ns/op	    775525 report-B	27391826 B/op	  153336 allocs/op
BenchmarkResourceInspection/1000/effects-8       	      22	  14044472 ns/op	    775525 report-B	27391835 B/op	  153336 allocs/op
BenchmarkResourceInspection/1000/effects_entry-8 	      30	  13460932 ns/op	      1188 report-B	26421357 B/op	  146335 allocs/op
BenchmarkResourceInspection/1000/effects_entry-8 	      27	  13446590 ns/op	      1188 report-B	26421354 B/op	  146335 allocs/op
BenchmarkResourceInspection/1000/effects_entry-8 	      26	  13543375 ns/op	      1188 report-B	26421345 B/op	  146335 allocs/op
BenchmarkResourceInspection/1000/resource_full-8 	      15	  21758767 ns/op	   1076125 report-B	31118242 B/op	  189403 allocs/op
BenchmarkResourceInspection/1000/resource_full-8 	      15	  21829803 ns/op	   1076125 report-B	31118248 B/op	  189403 allocs/op
BenchmarkResourceInspection/1000/resource_full-8 	      15	  21666472 ns/op	   1076125 report-B	31118188 B/op	  189403 allocs/op
BenchmarkResourceInspection/1000/resource_entry-8         	      26	  14261441 ns/op	      1488 report-B	27669764 B/op	  147430 allocs/op
BenchmarkResourceInspection/1000/resource_entry-8         	      25	  14041680 ns/op	      1488 report-B	27669747 B/op	  147430 allocs/op
BenchmarkResourceInspection/1000/resource_entry-8         	      25	  14298895 ns/op	      1488 report-B	27669740 B/op	  147430 allocs/op
BenchmarkResourceInspectionPrepared/effects-8             	     231	   1483551 ns/op	 2447914 B/op	   18671 allocs/op
BenchmarkResourceInspectionPrepared/effects-8             	     241	   1547257 ns/op	 2447989 B/op	   18671 allocs/op
BenchmarkResourceInspectionPrepared/effects-8             	     235	   1543998 ns/op	 2448701 B/op	   18672 allocs/op
BenchmarkResourceInspectionPrepared/resources-8           	     178	   2014223 ns/op	 2660005 B/op	   21362 allocs/op
BenchmarkResourceInspectionPrepared/resources-8           	     178	   1994192 ns/op	 2660994 B/op	   21363 allocs/op
BenchmarkResourceInspectionPrepared/resources-8           	     184	   2000674 ns/op	 2662126 B/op	   21364 allocs/op
PASS
ok  	github.com/nutria-lang/nutriac/compiler	20.277s
```

</details>

## Local distributed binary gates (experiment disabled)

Regular, 9.0% cap:

| Target | Baseline gzip bytes | Build gzip bytes | Change | Limit | Result |
|---|---:|---:|---:|---:|---|
| darwin-amd64 | 3488500 | 3784092 | +8.47% | 3802465 | PASS |
| darwin-arm64 | 3205460 | 3493784 | +8.99% | 3493951 | PASS |
| linux-amd64 | 3442721 | 3735017 | +8.49% | 3752565 | PASS |
| linux-arm64 | 3107323 | 3381431 | +8.82% | 3386982 | PASS |

Accelerated, 10.2% cap:

| Target | Baseline gzip bytes | Build gzip bytes | Change | Limit | Result |
|---|---:|---:|---:|---:|---|
| darwin-amd64 | 3488500 | 3828157 | +9.74% | 3844327 | PASS |
| darwin-arm64 | 3205460 | 3531378 | +10.17% | 3532416 | PASS |
| linux-amd64 | 3442721 | 3775972 | +9.68% | 3793878 | PASS |
| linux-arm64 | 3107323 | 3418509 | +10.01% | 3424269 | PASS |

All eight local gates pass against the frozen baselines. Darwin arm64 regular has 167 compressed bytes of headroom; recheck exact signed-head artifacts before a PR.

### Review follow-up: wide-literal work cutoff

The review found that a 280,001-element List literal allocated scratch
for every argument and kept merging unknown suffixes after exhausting the
100,000-visit work allowance. Reserve no argument storage when the remaining
visits cannot cover even its immediate children, and stop at the first
exhausted sibling. The assignment-discovery prepass is metered too.
Matched `BenchmarkResourceInspectionWideLiteral`, Apple M1, Go 1.27.4,
`-benchtime=1x -count=3`, medians; original signed PR head fa4e374
versus the review fix (same script and tagged compiler):

| Version / projection | Cumulative B/op | Allocations/op |
|---|---:|---:|
| Original ordinary | 334,819,840 | 1,680,302 |
| Original resources | 435,306,264 | 3,040,349 |
| Fixed ordinary | 334,825,048 | 1,680,306 |
| Fixed resources | 334,821,984 | 1,680,328 |

Resource inspection now has approximately the same allocation cost as
ordinary inspection on this deliberately over-limit workload, rather than
allocating another 100 MB. These are cumulative allocations, not retained
memory. The result remains explicitly unknown; the change does not weaken
any limit. Three single-iteration timings were variable; no latency claim
is made. The reproduction command is:

```sh
go test -tags 'nutria_experimental_resources nutria_experimental_prepared_program' ./compiler -run '^$' -bench '^BenchmarkResourceInspectionWideLiteral$' -benchtime=1x -count=3
```
