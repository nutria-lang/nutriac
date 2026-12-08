# Nutria Syntax for VS Code

Syntax highlighting, comments, and bracket pairs for `.nutria` files.
This extension has no code to activate, no language server, and no runtime
dependencies. It colors syntax while you type; it does not validate programs.

## Try it locally

From the repository root, launch a VS Code Extension Development Host:

```sh
code --extensionDevelopmentPath="$PWD/editors/vscode" examples/value_match/main.nutria
```

If you don't have the `code` shell command, enable it in VS Code with
**Shell Command: Install 'code' command in PATH** on macOS. To check what
a theme is coloring, use **Developer: Inspect Editor Tokens and Scopes**.

## Package a VSIX

Use Node.js 20 or later. From `editors/vscode`:

```sh
npx --yes --package @vscode/vsce@4.1.1 vsce package --no-dependencies
```

In VS Code, run **Extensions: Install from VSIX...** and select
`nutria-syntax-0.1.0.vsix`. This does not publish the extension.

## Test the grammar

From `editors/vscode`:

```sh
npm ci --ignore-scripts
npm test
```

The tests use the same TextMate tokenizer and Oniguruma engine as VS Code.
They check exact keyword and operator spans against the shared Zed fixture,
plus Unicode, closures, escapes, and recovery from an unfinished string.
