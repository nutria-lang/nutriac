# Nutria in Zed (development extension)

From a checked-out Nutria revision:

```sh
./editors/zed/prepare-dev.sh
```

The script builds `nutria` and prints an extension directory. In Zed,
run **zed: install dev extension** and select that directory. Keep the
directory and checkout while the extension is installed. The extension
uses Zed's local Rust/WASI build toolchain and loads the grammar from the
local checkout at its pinned commit; it does not need a registry release.
See [Zed's dev-extension guide](https://zed.dev/docs/extensions/developing-extensions)
for toolchain setup. The generated parser is committed; Node and the
Tree-sitter CLI are only needed to change it.

Put the built `nutria` on the PATH Zed sees or paste the JSON settings printed
to stderr. The binary path must end in /nutria, not just the directory:

```json
{
  "lsp": {
    "nutria": {
      "binary": {
        "path": "/absolute/extension/directory/nutria",
        "arguments": ["--lsp"]
      }
    }
  }
}
```

Open the program directory as a Zed project, not just an imported source
file. The editor looks for the nearest ancestor `main.nutria` within
the open workspace. The CLI can check programs with a different entry
filename directly. Syntax highlighting uses the Tree-sitter grammar;
live diagnostics use the same checker as `nutria --check` and can see
unsaved changes in open local imports. **Go to Definition** jumps to
functions (including local imported functions) and local declarations,
using unsaved edits in both files. If the current source does not
resolve a name, there is no jump. Built-ins and dynamic members are not
navigation targets. These features never execute the script.
This prototype does not provide completion, formatting, or project-wide
discovery of unrelated entry packages.
