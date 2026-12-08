#!/bin/sh
# Run from any directory with the Tree-sitter CLI installed.
set -eu
cd "$(dirname "$0")"
fixture=$(mktemp -d "${TMPDIR:-/tmp}/nutria-highlight-test.XXXXXX")
trap 'rm -rf "$fixture"' EXIT
cat > "$fixture/main.nutria" <<'NUTRIA'
pkg main
import enc/json

fun Main() {
    let case = "😃"
    // case "comment"
    match case {
        case "😃" { Println(case) }
        case String(s) { Println(s) }
        else {}
    }
    match {"case": case}["case"] {
        case "😃" { match true { case true {} else {} } }
        else {}
    }
    match json.TryLoad("input.json") {
        ok(result) { Println(result) }
        err(code, msg) { Println(code, msg) }
    }
}
NUTRIA
tree-sitter parse --quiet "$fixture/main.nutria"
tree-sitter query ../zed/languages/nutria/highlights.scm "$fixture/main.nutria" > "$fixture/captures"
test "$(grep -c 'keyword.*text: `case`' "$fixture/captures")" = 4
printf '%s\n' 'PASS: only the four ordinary arm heads highlight as case keywords'
