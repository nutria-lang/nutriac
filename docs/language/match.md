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

A type case can add an explicit Boolean guard. Nutria checks the type
first, then evaluates the guard with the optional binding in scope. If
the guard is false, matching continues with the next arm. A non-Boolean
guard is an error, just like a non-Boolean `if` condition.

```nutria
match age {
    case Int(n) if n < 2 { Println("infant") }
    case Int(n) if n < 18 { Println("minor") }
    case Int { Println("adult") }
    else { Println("not an integer age") }
}
```

An earlier guarded case does not make later cases of that type unreachable.
An earlier unguarded case of that type still does. Literal, `else`, and
Result arms do not accept guards. For conditions that do not select on a
common value, use `if` / `elseif`.

Put narrower cases first. Nutria reports a provably unreachable case before
execution, for example `case 0` after `case Int`. The final `else` is required.
There is no fallthrough. A match does not produce a value: `ret` inside an arm
still returns from the enclosing function, and `break` or `continue` still
applies to the enclosing loop.

A Result match uses the same keyword but still requires both `ok(value)` and
`err(code, message)`; it cannot mix those arms with `case` or `else`. Use that
form for Results rather than passing them to an ordinary match.

[Runnable example and tests](../../examples/value_match/main.nutria)
