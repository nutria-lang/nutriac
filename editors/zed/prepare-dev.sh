#!/bin/sh
# Build an isolated dev-extension directory. Does not change Zed settings.
set -eu
here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
repo=$(git -C "$here" rev-parse --show-toplevel)
rev=$(git -C "$repo" rev-parse HEAD)
git -C "$repo" cat-file -e "$rev:editors/tree-sitter-nutria/src/parser.c" || {
  echo "The Tree-sitter grammar must be committed before preparing the dev extension." >&2
  exit 1
}
out=$(mktemp -d "${TMPDIR:-/tmp}/nutria-zed.XXXXXX")
out=$(CDPATH= cd -- "$out" && pwd -P)
cp -R "$here/Cargo.toml" "$here/src" "$here/languages" "$out/"
if [ -f "$here/Cargo.lock" ]; then cp "$here/Cargo.lock" "$out/"; fi
python3 - "$repo" "$rev" "$here/extension.toml.in" "$out/extension.toml" <<'PY'
from pathlib import Path
import json
import sys
repo, rev, source, target = sys.argv[1:]
manifest = Path(source).read_text().replace("@GRAMMAR_REPOSITORY@", json.dumps(Path(repo).resolve().as_uri()))
Path(target).write_text(manifest.replace("@GRAMMAR_REV@", json.dumps(rev)))
PY
go build -C "$repo" -o "$out/nutria" ./cmd/nutria
printf '%s\n' "$out"
python3 - "$out/nutria" >&2 <<'PYTHON'
import json
import sys
print("Zed settings (development binary):")
print(json.dumps({"lsp": {"nutria": {"binary": {
    "path": sys.argv[1], "arguments": ["--lsp"],
}}}, "languages": {"Nutria": {
    "tab_size": 4,
    "formatter": "language_server",
    "format_on_save": "off",
    # Let only the formatter touch the buffer during Format Document.
    "remove_trailing_whitespace_on_save": False,
    "ensure_final_newline_on_save": False,
}}}, indent=2))
PYTHON
