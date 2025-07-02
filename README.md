# Nutria Compiler

This repository contains a minimal skeleton for the Nutria language compiler written in Go.

It currently supports tokenizing and parsing a very small subset of the language described in the [Nutria documentation](https://github.com/nutria-lang/nutria-docs/tree/main/docs).

## Directory Structure

- `cmd/nutria` – CLI entry point
- `compiler`  – high level compiler package
- `lexer`     – lexical scanner turning source code into tokens
- `parser`    – simple parser building an AST
- `ast`       – basic AST node definitions
- `token`     – token definitions

## Building

```
go build ./cmd/nutria
```

## Running

To parse a `.nu` source file and print the AST:

```
./nutria path/to/file.nu
```

This is only a start and not a fully working compiler yet.
