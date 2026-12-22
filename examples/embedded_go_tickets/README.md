# Call a selected Go SDK operation from Nutria

This local experiment links a narrow adapter into a Go host. A Nutria script
imports `host/tickets` and directly calls `tickets.Lookup(42)`. It receives
a `Result`: on success the payload is a read-only Nutria `Ticket` record
with `number` and `title`; a not-found or unusable response yields a stable
error code. It no longer prints a command for the host to interpret.

The host sets the allowed ticket number before execution. Without a registered
adapter the import is unavailable. With registration but without the exact
grant, the run stops before the callback; the denial cannot be caught as a
service error. One provider attempt is allowed per run, even if it fails.
Cancellation propagates to the Go callback and a late result is discarded.
The adapter returns scalars only, validates a bounded title, and never passes
raw Go errors or SDK objects into Nutria.

The example uses a fake HTTP transport with no credentials or live requests.
The Go adapter fixes the repository and only uses the SDK's issue GET. This
does not sandbox arbitrary Go code: the program embedding Nutria must trust
the callback and supply any provider-side time and response-size limits.

From a patched runtime checkout, run with Go 1.25 or later:

```sh
cd examples/embedded_go_tickets
go test -race ./...
go vet ./...
go run .
```

The compiler adapter itself adds no SDK dependency. This is not a general Go
package loader, a stable plugin API, or support for host modules in stock
`--check` or `inspect`. Start from runtime commit
`2f52f5af8a1d65b8820450be08b5e33d3b93dd5f` if applying the standalone patch.
