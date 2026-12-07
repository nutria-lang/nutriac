# Nutria performance baseline

The interpreter baseline is commit [0f35644](https://github.com/nutria-lang/nutriac/commit/0f35644911096d364b2eec96d207c9ad52624c30).
Interpreter source was unchanged while adding and running this harness.

## First measurement (2026-12-06 UTC)

Apple Silicon: Apple M1; macOS 26.7.3; go version go1.27.4 darwin/arm64.
Seven samples per workload, 250 ms target per sample, one Go execution
slot (GOMAXPROCS=1), CGO disabled. These are warm-process or warm-filesystem measurements,
not cold disk or battery/performance-mode characterizations. Range is the
observed sample min/max, not a confidence interval. The original samples
are in [baseline-0f35644.txt](baseline-0f35644.txt).

| Workload | Median per operation | Sample range | Median bytes allocated/op | Median allocations/op |
| --- | ---: | ---: | ---: | ---: |
| ParseSalesReport | 24.3 µs | 24.1 µs–25.7 µs | 52,480 | 433 |
| EvalLoopCalls | 648.1 µs | 626.5 µs–772.9 µs | 717,264 | 8,610 |
| EvalWordCount1001 | 738.2 µs | 730.6 µs–805.1 µs | 586,616 | 3,789 |
| EvalRankRows1024 | 12.10 ms | 11.87 ms–12.90 ms | 6,087,248 | 114,506 |
| RunSalesReport | 174.7 µs | 171.9 µs–177.0 µs | 79,604 | 756 |
| CLIHello | 3.26 ms | 3.22 ms–3.46 ms | – | – |

## What is measured

- `ParseSalesReport`: lex and parse three already-read source files. Counts
  parsed functions; excludes source I/O, import resolution, and evaluation.
- `EvalLoopCalls`: 1,000 loop iterations calling a Nutria function,
  doing integer arithmetic, and updating a local. Lexer, parser, and setup
  are outside the timer. Checks the returned sum.
- `EvalWordCount1001`: count 1,001 distinct in-memory words with
  dictionary updates and explicit defaults. Checks all counts and order.
- `EvalRankRows1024`: stable list copy and callback sorting using a
  deterministic shuffled fixture. Checks every row against a Go reference
  ordering and verifies that the input order did not change.
- `RunSalesReport`: in-process public `Run` API on a copied, fixed bundle,
  including file reads, parsing, imports, JSON loading, and output. Checks
  exact report bytes. No separate process startup.
- `CLIHello`: build excluded; launch the CLI from outside the checkout
  and check stdout. Includes the parent process launch/output overhead and
  minimal script work. Child process allocations are not measured.

## Running and comparing

```sh
# From the baseline checkout:
scripts/bench.sh | tee /tmp/nutria-baseline.txt
# From the candidate checkout, on the same machine:
scripts/bench.sh | tee /tmp/nutria-candidate.txt
```

Use the **same command** for a before/after comparison, including sample
settings. Keep the machine, OS, Go version, power conditions, benchmark
harness, and fixtures the same. To isolate an interpreter change, use the
same benchmark test, runner script, and example files in both worktrees;
only vary the interpreter source. Compare repeated results and allocation
counts, not a single sample. The default command builds the CLI once before
measuring and does not install dependencies or change the source tree.

The separate GitHub Actions workflow publishes an informational Linux
sample to its job summary. Do not compare shared-runner absolute timings
against this Mac baseline or enforce a timing threshold until there are
repeat measurements from a controlled runner.
