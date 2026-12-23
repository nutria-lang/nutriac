# Experimental Nutria package-to-WASI

This is an opt-in experiment for [#95](https://github.com/nutria-lang/nutriac/issues/95), not a graduated `nutria build` command. Use Go **1.27.4** and Wasmtime **52.0.1** for the reproduced measurements. Build from the trusted Nutria checkout (the builder and `-repo`, if specified, must refer to the same revision). It packages interpreted Nutria source, not program-specific Wasm instructions.

```sh
go build -tags nutria_package_wasi -o /tmp/nutria-wasm-build ./cmd/nutria-wasm-build
/tmp/nutria-wasm-build -o /tmp/review.wasm experiments/package-wasi/worker
wasmtime run --dir "$PWD/experiments/package-wasi/data::/data" /tmp/review.wasm \
  --data-root=/data --caps=/data/policy.json -- current.json
# ready:human_review
wasmtime run --dir "$PWD/experiments/package-wasi/data::/data" /tmp/review.wasm \
  --data-root=/data --allow-read=stale.json -- stale.json
# hold:stale_test_evidence
```

Source packages are captured by the existing checker, checked again with the same frozen virtual import graph, and embedded with the existing interpreter. No directory walk for unrelated assets, no execution during build, no runtime filesystem source discovery. A directory input selects `main.nutria`; a file input identifies the entry explicitly. Imports that depend on symlink aliases are not supported in the prototype. Source literals/comments remain inspectable in the output; packaging is not encryption or obfuscation. Build output cannot overwrite an existing file. No network fetch of Go modules is needed or allowed by the packager.

Permissions belong to each invocation. The launcher must restrict WASI preopens and also pass exact `--allow-read` names (or the existing strict `--caps` policy parser). The trusted policy path is a guest-visible runtime configuration file, not an implicit guest read grant. Input `--data-root` defaults to `.` and is independent of immutable virtual `/__nutria_source` diagnostics. No live network, clock, environment grants, writable filesystem or host adapter API in this first slice. The `--` boundary is required for guest arguments. Host-selected step limits remain bounded by `MaxRunSteps`; Wasmtime's memory/fuel/timeout limits are separate. stdin/stdout are provided by the launcher, as with other WASI commands.

The WASI exact-read adapter walks each component with no-follow directory descriptors and validates regular files. The launcher must use a trusted stable root and regular-file data mounts; the pinned Go WASI `Openat` implementation does not provide native `O_NONBLOCK`/descriptor-relative `Fstatat` guarantees against concurrent host replacement with blocking special files. This is not a security boundary for arbitrary untrusted Wasm or malicious host filesystems. Use engine-enforced limits and an independently confined process for untrusted modules. The Node WASI smoke is interoperability evidence only, not a claim that Node is a secure sandbox.

## Verification

```sh
go test ./...
go test -tags nutria_package_wasi ./...
go vet -tags nutria_package_wasi ./...
python3 experiments/package-wasi/verify.py \
  --builder /tmp/nutria-wasm-build --wasmtime "$(command -v wasmtime)"
```

The integration harness builds actual files and tests file grants, symlinks, separate data root, no-overwrite, source graph, exact step limits, argument separation, stdin, host timeout/fuel/memory, and stable application output. The Go compiler tests compare native execution and virtual source execution including billed steps. Performance measurements are separate from the implementation harness; see [ADR-0033](../../docs/adr/0033-package-to-wasi.md).
