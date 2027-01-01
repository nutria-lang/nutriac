# Look up the standard library

`nutria doc` describes the packages, functions and types of the installed version:

```sh
nutria doc                    # every package, and a short example program
nutria doc io/text            # every export of one package
nutria doc text.Split         # one function
nutria doc Println            # a function that needs no import
```

A package can be named by its import path or by its default alias, so `io/text.Split` also works.
The command covers standard packages only, not packages in a local program.

```text
$ nutria doc text.TryLoad
import io/text
// Read, search, split and format text.

text.TryLoad(path: String) Result
    Read a whole file, or return err not_found, io_error or invalid_utf8.
    Effects: fs.read
    Needs: --allow-read=PATH
```

Signatures use the syntax of a function declaration.
A parameter without a type accepts several types or a value that no contract can name, such as a compiled pattern.
A missing result type means the function returns such a value, a stream, or nothing useful.
`values...` accepts any number of arguments, and `mode = "exact"` can be left out.

`Needs` is the option that a native script run must grant.
See [host access by runtime](runtime.md#host-access-by-runtime) for the rules, and [effects](effects.md#categories) for the effect names.

## JSON for tools

`--format=json` prints one object on one line:

```sh
nutria doc --format=json text.TryLoad
```

```json
{
  "schema_version": 1,
  "packages": [
    {
      "path": "io/text",
      "name": "text",
      "summary": "Read, search, split and format text.",
      "exports": [
        {
          "name": "TryLoad",
          "kind": "function",
          "signature": "text.TryLoad(path: String) Result",
          "summary": "Read a whole file, or return err not_found, io_error or invalid_utf8.",
          "effects": ["fs.read"],
          "grant": "--allow-read=PATH",
          "cli": true,
          "arguments": {
            "min_args": 1,
            "max_args": 1,
            "alternatives": [[["String"]]]
          }
        }
      ]
    }
  ]
}
```

Every query returns this shape.
The overview has no `exports`, and adds an `example` field with the source of a complete program. Individual exports may also have an additive `example` field containing a tested usage snippet; absence means no snippet has been curated yet. The shared language server uses the installed catalog for native completion descriptions, hover, and parameter hints.
`kind` is `function` or `type`.
`name` in a package is its default alias, and is empty for `builtin`, which is not imported.
`grant` is left out if a script run needs none.
`cli` describes the native Linux/macOS CLI, not browser/WASI availability or actual authority. `text.TryCreate` needs an exact native create grant or trusted Go adapter.
Functions include additive `arguments` metadata. `min_args` and `max_args` are
inclusive; `max_args: -1` means variadic. Each alternative lists accepted
outer kinds per argument position (the final position repeats for variadic
calls). A null position means no statically enforced kind rule. Correlated
alternatives distinguish, for example, two Ints or two Floats in
`math.Min` from arbitrary mixed numeric arguments. Types have no argument
metadata. These rules are conservative, not a promise that a call will
succeed: runtime validation still checks values, grants and other conditions.
A consumer should reject an unknown schema version and tolerate additive fields
within a supported version. Consumers that reject every unknown key need updating.

### Structured native descriptors

The optional schema-v1 `contract` object now covers every native export in
the all-build catalog, including the `datetime.Timestamp` type symbol.
An older binary may still omit contracts.
Only names actually registered in the installed build are returned. JSONPath
and typed JSON require their experimental tags; List transformations are absent
from isolated typed-loop builds unless parallel support is enabled.
An absent contract means not yet enriched, not a guarantee of no effects or
failures. This does not change Nutria syntax or checker behavior.

For `math.Min`, the two ordered `returns` shapes correspond to the two
ordered argument alternatives: Int, then Float. A single return shape applies
to all alternatives. Shapes can carry a List or Set's `element`, a
Result's `success`, or a Tuple's ordered `items`. A Dict can describe
either its value `element` or its fixed `fields` (name and shape).
A `union` has ordered `options`; `null` describes null (including the
internal return of valueless procedures) and `never` means there is
no possible success payload. The type symbol has `returns: []` and a
`type_shape`, not a callable signature or argument rule.
`json_value` describes a JSON-compatible dynamic value rather than a
language type. To preserve schema-v1 compatibility, `json.TryQuery` retains
its existing element `kind: "unknown"` and `reason` and adds the optional
`refined_kind: "json_value"`. Consumers may use this refinement when recognized;
older consumers can continue reading the original fields. Opaque JSON
Document, compiled JSONPath/glob/regex, text replacer, random generator,
duration and Timestamp shapes identify distinct runtime values; they
are not promises of JSON serialization or general-purpose type syntax.
The JSON item stream, text line stream and text result stream shapes
describe values emitted during consumption, not materialized collections.

An `unknown` shape has a reason and may have a bounded `relationship` with
a zero-based `argument_index`:

- `argument`: the returned value is the supplied argument.
- `argument_element`: an element from the input List (e.g. Filter).
- `callback_return`: a successful callback's returned value (e.g. Map).
- `result_success`: the supplied Result's success payload (Value).
- `type_operand`: the statically resolved Nutria contract (Decode).

These relationships describe successful returns, not permanent element kind
facts for mutable values, implicit coercion, or generic inference.

`failures.recoverable_codes` describes error-valued Results returned directly
by the native export (including a possible direct Result in a union or return
alternative, but not a Result inside an ordinary List or Dict). For an
explicit JSON item stream or text result stream these codes are emitted during consumption.
`recoverable_code_argument_index` indicates a user-supplied code, as in
`result.Failure`; it is data, not authority. This field requires a directly returned Result.
`recoverable_complete` distinguishes an audited empty set from an incomplete
enumeration. For example, `result.Value` can forward an inner failed Result
with a code supplied by the caller; its enumeration is incomplete.
Likewise `dict.Get` and `list.Pop` may forward a failed Result stored by
the caller; `list.TryPop` instead wraps its element in a new Result.
`fatal_categories` and `fatal_codes` are known examples, not an
exhaustive fatal list: cancellation, resource exhaustion, argument errors
and capability denials remain fatal where applicable. See [diagnostics](diagnostics.md).

`capabilities.requirements` names required capability categories, resources
and zero-based argument positions where known. `complete: false` means
requirements cannot be exhaustively established by this descriptor (e.g. a
callback). A known empty list is different. `conditional: true` indicates
that a requirement depends on the execution path or input: `text.WordCounts`
can consume a file or stdin line stream, and HTTP tests use declared fixtures
instead of live HTTPS. The resource selectors for these cases describe the
source of the stream or URL, not a literal path argument. Metadata does not evaluate grants,
show active credentials/permissions, or authorize anything. Runtime checks
remain authoritative.

`availability.installed` is true only for an export actually present in the
current build's registry. Platform classes and build condition describe where
the export can exist, not authority or guarantee of successful execution.
For example, `json.TryStdinItems` is registered on native, JS/WASM and WASI,
but only native script execution with exclusive stdin can consume items.
The separate [all-build source catalog](../generated/native-api-catalog.json)
has no installed claim and now sets `enriched_complete: true` because each
source export has an audited contract. This does not mean every dynamic
return, recoverable code, or capability requirement is statically known;
explicit unknowns and incomplete enumerations remain. It includes build-gated names. Its argument rule diagnostic fields are null
when no dedicated diagnostic is supplied. Do not use it instead of checking
the installed binary.

Regenerate with `go generate ./compiler`; verify with
`(cd compiler && go run ../internal/cmd/gennativedocs -check)`. Edit
`compiler/native_docs.json` rather than the generated Go files. Generated compact rows retain
pre-encoded schema-v1 JSON. Selected
documentation queries return independently owned contract bytes; ordinary
execution and checking do not decode them. Runtime
registrations remain the availability authority and effect inspection remains
the effect authority during this prototype.



An unknown name prints a [diagnostic](diagnostics.md) to stderr and exits with status 1:

```text
$ nutria doc text.Spilt
error[N2001]: package io/text does not export "Spilt"
hint: Did you mean "Split"?
```

An unknown export is N2001 and an unknown package is N2012.
With `--format=json` the diagnostic is JSON too.
Invalid options and an empty name exit with status 2.
