# Nutria

Nutria is a small language that scales with your ideas. It pairs Go-style
packages with Python-style dynamic execution. Optional runtime contracts and
built-in tests help you catch mistakes as a script grows.

[Try the playground](https://play.nutrialang.org/) · [Download v0.7.0](https://github.com/nutria-lang/nutriac/releases/tag/v0.7.0) · [Effective Nutria](https://nutrialang.org/effective-nutria/)

## Your first five minutes

1. **Run Hello World in your browser.** Open the [playground](https://play.nutrialang.org/)
   and click **Run**. You'll see `Hello, world!`. Then pick **Guided sales report**
   from **Examples** to run a larger program and try **Test**.
2. **Download and unpack Nutria.** The archive includes the binary, examples,
   and sample data. You don't need Go or a source checkout.

   | System | Download |
   | --- | --- |
   | macOS, Apple silicon | [darwin-arm64](https://github.com/nutria-lang/nutriac/releases/download/v0.7.0/nutria-v0.7.0-darwin-arm64.tar.gz) |
   | macOS, Intel | [darwin-amd64](https://github.com/nutria-lang/nutriac/releases/download/v0.7.0/nutria-v0.7.0-darwin-amd64.tar.gz) |
   | Linux, x86-64 | [linux-amd64](https://github.com/nutria-lang/nutriac/releases/download/v0.7.0/nutria-v0.7.0-linux-amd64.tar.gz) |
   | Linux, ARM64 | [linux-arm64](https://github.com/nutria-lang/nutriac/releases/download/v0.7.0/nutria-v0.7.0-linux-arm64.tar.gz) |

   In a terminal, go to your download directory. Unpack the archive, using
   its name and matching folder in place of the Apple silicon example here.
   Published hashes are in [SHA256SUMS](https://github.com/nutria-lang/nutriac/releases/download/v0.7.0/SHA256SUMS).

   ```sh
   tar -xzf nutria-v0.7.0-darwin-arm64.tar.gz
   cd nutria-v0.7.0-darwin-arm64
   ./nutria examples/hello_world/main.nutria
   ```

3. **Run and test a real script.** The sales report reads bundled JSON and
   prints a summary. Change the input filename to try different data.

   ```sh
   ./nutria examples/sales_report/main.nutria january.json
   # {"orders":2,"total_cents":4600}
   ./nutria test examples/sales_report/main.nutria
   # 2 passed, 0 failed
   ```

Next: [run the report on your own data](examples/sales_report/README.md) or
read [Effective Nutria](https://nutrialang.org/effective-nutria/) for guidance
on writing, testing, and sharing scripts.

## Explore the examples

- [Word frequency](examples/text_word_frequency): tokenize plain text and rank words.
- [Streaming word counts](examples/stream_word_counts): count words without loading the whole file.
- [Value and type match](examples/value_match): use ordered cases and an explicit fallback.
- [HTTPS JSON](examples/https_json): try the offline sample or opt in to a specific host locally.
- [Testing](examples/testing): see co-located assertions, isolated fixtures, and diagnostic checks.

The CLI runs the package containing the entry file. Canonical source files
end in `.nutria`. An explicit `.nu` entry file runs in legacy mode; a `.nutria`
package does not pick up a Nushell `.nu` file sitting next to it.

## Build from source

From a checkout, use Go 1.21 or later:

```sh
go test ./...
go build -o ./nutria ./cmd/nutria
./nutria examples/hello_world/main.nutria
```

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
[The runtime specification](docs/language/runtime.md) describes the current
language. Nutria is pre-1.0. Native scripts can opt in to bounded
[HTTPS JSON requests](docs/language/network.md) with an explicit host grant.
The playground stays offline. Classes, static typing, code generation, and
third-party package management are not part of this release.

### Checking code without running it

Use `nutria --check main.nutria` to parse the entry package and its local
imports, validate names, and report independent errors without executing
the script. Add `--diagnostic-format=json` for one JSON object per
diagnostic on stderr. The [Zed development extension](editors/zed) adds
syntax colors, live diagnostics, and Go to Definition from the same
checker, including unsaved edits and project-local imports.
