# Nutria

Nutria is a modern programming language inspired by Go and Python. It pairs
Go-style packages and a small, readable syntax with Python-style dynamic
execution. The goal is to express ideas quickly with checks that catch
mistakes, and to make writing and sharing little programs feel good.

Nutria is in active pre-1.0 development. It uses a
dependency-free Go tree-walking interpreter. Users of a built binary do not
need a separate language environment. Start with small data utilities;
the JSON report is the end-to-end example.

## Run it

From this checkout, build and test with Go 1.21 or later:

    go test ./...
    go build -o ./nutria ./cmd/nutria
    ./nutria examples/hello/main.nutria
    ./nutria examples/if_else/main.nutria
    ./nutria examples/value_match/main.nutria
    ./nutria examples/loop_range/main.nutria
    ./nutria examples/string_iteration/main.nutria
    ./nutria examples/compound_assignment/main.nutria
    ./nutria examples/https_json/main.nutria
    ./nutria examples/sales_report/main.nutria
    ./nutria examples/word_frequency/main.nutria
    ./nutria examples/text_word_frequency/main.nutria
    ./nutria examples/list_preview/main.nutria
    ./nutria examples/json_batch/main.nutria
    ./nutria examples/gcd/main.nutria
    ./nutria examples/numeric_conversions/main.nutria
    ./nutria examples/rounding/main.nutria
    ./nutria examples/numeric_bounds/main.nutria
    ./nutria examples/integer_strings/main.nutria
    ./nutria examples/regex_log/main.nutria

The sales report outputs {"orders":3,"total_cents":1999}. It reads a JSON
file, calls a sibling file's function, imports a local package, and emits
deterministic JSON so the output can be piped into another tool. Pass a
relative filename after the script to use different data without editing
the code: `./nutria examples/sales_report/main.nutria january.json`.
See the [sales-report quickstart](examples/sales_report/README.md) for the
input format and failure behavior. The
word-frequency example counts a pre-tokenized JSON list in a single pass
using indexed dictionary assignment and `dict.Get`. The [plain-text example](examples/text_word_frequency)
reads a bounded UTF-8 book excerpt, tokenizes it, and prints the top ten. The
[streaming example](examples/stream_word_counts) counts a UTF-8 file without
loading it all into memory. The list preview builds
rows with `list.Append`, ranks them with a named comparator passed to
`list.Sorted`, and copies a prefix with strict `list.Slice`. The ranking is
count descending, then word ascending for ties. Two examples test
Result `match`: the JSON batch skips each recoverable error; the
sales report falls back only when its optional `settings.json` is missing.
A settings file such as `{"adjustment_cents": -100}` in the sales report
directory changes the example total to 1899 cents. The GCD example uses `for condition` to compute the result
iteratively. Its `a: Int` and `b: Int` parameter contracts check callers
at runtime without restricting reassignment inside the function.
[Ordinary match](docs/language/match.md) adds ordered literal and outer-type
cases with an explicit fallback.

The CLI runs the package containing the entry file. Canonical source files
end in .nutria. Explicit .nu entry files run in legacy mode; a .nutria
package does not pick up a Nushell .nu file sitting next to it.

### Test a package

Run `./nutria test examples/testing/main.nutria` to try co-located assertions,
isolated fixture files, and fatal diagnostics. See the [testing guide](docs/language/testing.md)
for replaying one test and declaring fixtures.

## Interactive prompt

Run `nutria --repl` to try expressions without creating a program:

```text
nutria> let price = 12
nutria> price * 3
36
nutria> price = 7
nutria> import collections/list
nutria> list.Slice([10, 20, 30], 0, 2)
[10, 20]
nutria> :quit
```

Enter one expression, assignment, declaration, or standard-library import
per line. Names live in the current session; earlier inputs never rerun.
Bare expressions display their values, while assignments and imports are
quiet. An ordinary error returns to the prompt with the input highlighted;
effects that already happened before a runtime error are not undone. Use
`:quit` or EOF to exit. In a macOS or Linux terminal, Ctrl-C cancels the
current input without clearing session variables. A one-line paste can use
the full 64 KiB input limit. No history is saved. Standard-library file reads
are confined to the directory where the REPL starts. Each input is bounded;
if retained values exceed the session budget, start a new session.
Piped input omits prompts, and `--diagnostic-format=json` gives the same
structured errors as script mode.

## Formatting

    nutria fmt main.nutria          # preview to stdout; leaves the file alone
    nutria fmt --write main.nutria  # replace the file only if it changes

The formatter uses one style with four-space indentation and no configuration.
It normalizes spacing without wrapping or reordering imports. Existing line
breaks, literal spellings, and comment contents stay intact. It formats one
regular file at a time; it does not load imports, check names, or execute code.
A syntax error leaves the file unchanged. Add `--diagnostic-format=json` to
get the same structured diagnostic format as `nutria --check`. In Zed,
[Format Document](editors/zed/README.md) uses the same formatter on the
unsaved buffer. Formatting on save is off in the provided setup.

## Diagnostics

By default, errors show a source range and caret where available. For
tools, `--diagnostic-format=json` emits compact JSON Lines to stderr.
See [diagnostic codes and output formats](docs/language/diagnostics.md).

## Performance

Run `scripts/bench.sh` to measure parsing, interpreter workloads, and CLI
startup. See the [pinned baseline and comparison method](docs/performance/README.md).

## Language status

[The v0.2 charter update and migration guide](docs/language/v0.2.md)
explain the declaration rules and changes from v0.1.
[The language specification](docs/language/spec.md) describes syntax and semantics.
[The runtime reference](docs/language/runtime.md) records the choices
made in this branch. The old external documentation is aspirational where
it disagrees. Classes, static typing, assert-based typing, code
generation, third-party package management, and network access are deferred.

Try the report example from outside the repository using the absolute path
to both the interpreter and the entry file. It works without changing
directories. To validate the portability claim with another person, hand
them the interpreter for their platform and the fixture directory; compare
time to first output and ease of troubleshooting with a Python version.

### Checking code without running it

Use `nutria --check main.nutria` to parse the entry package and its local
imports, validate names, and report independent errors without executing
the script. Add `--diagnostic-format=json` for one JSON object per
diagnostic on stderr. The [Zed development extension](editors/zed) adds
syntax colors, live diagnostics, and Go to Definition from the same
checker, including unsaved edits and project-local imports.
