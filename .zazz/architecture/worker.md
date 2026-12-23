# Worker lifecycle

## Request boundary

A process resolves its working directory and fixes a scope. A single coordinator accepts batches serially. It reads regular files under an `os.Root` and compares the selected paths and full bytes with the previous snapshot. A difference closes the existing resolver and drops the document store. Only the indexes needed by the batch are initialized.

Up to four goroutines use immutable input and distinct result slots. The server serializes JSON-RPC writes and dispatches replies by request ID. After all operations finish, the worker reads the scope again. A changed snapshot discards the whole batch and closes the resolver. A second overlapping change returns an error. A stable batch with an individual error also retires the resolver before the next batch.

## Go identity

The Go resolver requires a selected root `go.mod`. It starts `gopls serve` with workspace mode and dependency downloads disabled, converts validated byte positions to UTF-16 and requests the definition. Multiple definitions yield ambiguity. For references it queries the verified declaration and requires that declaration in the returned set. Returned locations must be selected local Go files. A mismatched spelling or invalid range fails the request.

## Cost and limits

Full reads twice per batch cost time and memory even when the index is warm. A documentation edit can restart the Go server. Restrict scope deliberately. Disk snapshots cannot observe unsaved buffers, edits that revert between scans, concurrent changes after the final read, or changes to dependencies outside scope. This design assumes a trusted checkout, local tools and a single module. It does not establish a filesystem sandbox around gopls.

The [peer-edit experiment](../evaluation/token-efficiency-results.md#peer-edits) showed why server lifetime matters. File notifications may reduce restart cost but need independent validation. Tests for edits of equal size and timestamps, retries and repeated churn live in [backend_test.go](../../backend_test.go).
