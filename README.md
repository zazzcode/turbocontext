# TurboContext

**Fast local context retrieval for coding agents and developers.**

TurboContext finds the Markdown section that explains a rule, the guides that link to it, and the Go code behind a symbol. It returns compact JSON with file paths and line numbers so you can read the relevant lines in their original context.

**Prototype · Go and Markdown · saved files only.** No model, hosted service or database is required. Go identity comes from `gopls`. The research graph lives in a separate module.

## Try it in this checkout

The Go module is `github.com/zazzcode/turbocontext`. Build the `turbocontext` command from the repository root.

Use a trusted checkout. The module targets Go 1.25 and was tested with Go 1.27.3. For Go queries put `gopls` on PATH and have your module dependencies available locally. The tested version was v0.24.0. Markdown queries work without `gopls`.

```sh
go build -o bin/turbocontext .
bin/turbocontext -scope .zazz/project find "release gates"
bin/turbocontext -scope .zazz/project in "release gates"
bin/turbocontext -scope .zazz/project follow "project guide" "release gates"
bin/turbocontext definition main.go:70:14
bin/turbocontext references main.go:70:14
```

The Go example points at `build` in this revision. Positions are one-based lines and UTF-8 byte columns. Use the identifier's current position after edits.

For another project, run the binary by absolute path from its root. Start with `-scope AGENTS.md` or a small set of documents. For Go, work from one module root and include `go.mod`, its sources, tests and all relevant callers. The default `.` selects **top-level files only**. Named directories recurse. There is no repository-wide daemon.

## Reuse a session

```sh
printf '%s\n' '[{"id":"a","op":"find","query":"release gates"},{"id":"b","op":"in","query":"release gates"}]' \
  '[{"id":"c","op":"definition","query":"main.go:70:14"}]' | bin/turbocontext -scope .,.zazz/project batch
```

One process reads one JSON array per line and returns answers in request order. Keep stdin open to reuse the index and a lazy Go worker across batches. Separate shell invocations start cold.

| Operation | Result |
|---|---|
| `find QUESTION` | Best Markdown section and heading line |
| `in QUESTION` | Lines linking explicitly to that section's anchor |
| `follow QUESTION [LABEL]` | Outgoing local Markdown destinations, optionally filtered by label words |
| `definition POSITION` | Verified declaration and name |
| `references POSITION` | Declaration and other reference positions, including tests |

Use at least two distinct meaningful words of four or more ASCII letters or digits. Read the cited source before relying on it. A tie, miss or error calls for direct inspection. [Limits and JSON contract](docs/cli.md) cover scope, edits and fallback.

## Where reuse helps

For repeated lookups, batch requests to share the Markdown index and a single `gopls` process while the selected files stay unchanged. This avoids rebuilding the index and starting a new language server for every request.

In an [earlier four-worker experiment](.zazz/evaluation/token-efficiency-results.md#reusing-gopls), sharing `gopls` increased throughput from 2.81 to 17.34 correct tasks per second on repeated batches. Both routes returned the same amount of visible text. That experiment used a research driver. We have yet to measure end-to-end agent time or model input savings with this CLI.

## For coding agents

Use the [client guide](docs/agents.md) for Claude Code, Codex, Antigravity and Cursor. Each can be piloted with the same short instruction in a terminal-enabled session. Client configuration and MCP are outside this prototype.

## Development

```sh
go test -race ./...
go vet ./...
```

The [test guide](.zazz/standards/testing.md) also covers the separate [historical experiments](research/README.md). See the [living vision](.zazz/project/vision.md), [project guide](.zazz/project/README.md), [architecture](.zazz/architecture/README.md), [proposals](.zazz/proposals/README.md) and [learnings](.zazz/learnings/README.md).

Distributed under the [GNU GPL v3](LICENSE). [Source and adaptations](NOTICE.md).

## Private projects

Run the standalone executable from a private or commercial checkout. No embedding is required. Running it alone does not require publishing the files you search. See [GPLv3 section 2](LICENSE#L154). Distributing TurboContext, modified versions or combined software raises separate licensing questions.

TurboContext itself needs no hosted model. Your coding client may send commands, filenames, headings or excerpts to a provider. Check that client's data settings before using private material.
