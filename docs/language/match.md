# Match statements

An ordinary match evaluates its subject once, then runs the first matching arm:

```nutria
match value {
    case 0 { Println("integer zero") }
    case Int(n) { Println(n) }
    case Float { Println("float") }
    case false { Println("false") }
    else { Println("something else") }
}
```

Literal cases support integers, floats, strings, Booleans, and `null`. Numeric
literals can include a sign. A literal uses the same equality as `==`:
`0`, `0.0`, and `false` are different; `-0.0` and `0.0` are equal.

Type cases check only the outer type: `Int`, `Float`, `Bool`, `String`,
`List`, `Dict`, or `Set`. For example, `List` also matches a list with mixed
element types. An optional name, as in `Int(n)`, is reassignable and visible
only in that arm, with the usual no-shadowing rule. The word `case` remains
available as an identifier elsewhere.

Put narrower cases first. Nutria reports a provably unreachable case before
execution, for example `case 0` after `case Int`. The final `else` is required.
There is no fallthrough. A match does not produce a value: `ret` inside an arm
still returns from the enclosing function, and `break` or `continue` still
applies to the enclosing loop.

A Result match uses the same keyword but still requires both `ok(value)` and
`err(code, message)`; it cannot mix those arms with `case` or `else`. Use that
form for Results rather than passing them to an ordinary match.

[Runnable example and tests](../../examples/value_match/main.nutria)
