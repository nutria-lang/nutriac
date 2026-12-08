#!/bin/sh
# Run from any directory with the Tree-sitter CLI installed.
set -eu
cd "$(dirname "$0")"
fixture=$(mktemp -d "${TMPDIR:-/tmp}/nutria-highlight-test.XXXXXX")
trap 'rm -rf "$fixture"' EXIT
cp ../fixtures/highlights.nutria "$fixture/main.nutria"
tree-sitter parse --quiet "$fixture/main.nutria"
tree-sitter query ../zed/languages/nutria/highlights.scm "$fixture/main.nutria" > "$fixture/captures"
test "$(grep -c 'keyword.*text: `case`' "$fixture/captures")" = 4
printf '%s\n' 'PASS: only the four ordinary arm heads highlight as case keywords'
for op in '~' '<<=' '>>=' '&=' '^=' '|=' '&' '^' '|' '<<' '>>'; do
    grep 'operator' "$fixture/captures" | grep -F "text: \`$op\`" >/dev/null
done
printf '%s\n' 'PASS: all bitwise and compound operators tokenize for highlighting'
