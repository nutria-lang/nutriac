# Testing Nutria code

Place a test block alongside ordinary functions:

```nutria
pkg math_checks

import (
    core/test
    math
)

test "absolute value reports overflow" {
    let result = math.TryAbs(-9223372036854775808)
    test.ExpectError(result, "out_of_range")
}
```

Run `nutria test path/to/file.nutria` from any directory. This discovers test
blocks in the entry package in source order, including sibling source files.
A test package need not have a `Main`. Normal runs parse test syntax but never
execute test bodies. Tests in imported packages are not discovered.

`test.Equal(actual, expected)` checks scalar values with no type coercion.
`test.ExpectError(result, code)` compares the stable Result error code. An
assertion mismatch produces `N5001` at the assertion's call site. Run tests
with `--diagnostic-format=json` (before the entry file) for one JSON record
per case, or rerun a single case with `--match "exact test name"`. The suite
exits with status 1 for failed tests and 2 for invalid invocation or setup.

## Declared fixtures and fatal diagnostics

Place an optional `.nutria-tests.json` next to the entry file:

```json
{
  "fixtures": {"reads an order": ["orders.json"]},
  "fatal": [
    {"name": "rejects bad argument", "entry": "fatal/main.nutria"},
    {
      "name": "preserves output when input is invalid",
      "entry": "report/main.nutria",
      "files": ["settings.json"],
      "report": "report.json"
    }
  ]
}
```

Every test gets a fresh temporary directory and runtime state. Ordinary tests
receive the package's source graph and only their declared data files.
Each fatal fixture receives its entry file and the listed files, including any
additional required source files. Fatal file and report paths are relative to
the fixture entry directory. Files must be regular and local, with no symbolic
links. The runner bounds fixture count and size and never launches a shell.

For a fatal fixture, put one inline `// want-error N3001` marker on the source
line meant to fail. The runner starts a new Nutria process and requires exit
status 1 and one diagnostic with that code, file, and line. A timeout or a
different line is a test failure. If a seeded `report` is declared, stdout
is staged and replaces it only on success; the negative test also checks that
the previous report's bytes remain unchanged.

All top-level [examples](../../examples) have co-located tests. CI runs
`nutria test` on each package. The [runner example](../../examples/testing)
exercises all three paths.
Seeded generators, shrinking, and simulated I/O are not part of this first
version.
