# Contextmap

Find the rule, its backlinks or the Go declaration behind a reference. Contextmap is a local CLI for developers and coding agents. It returns small JSON answers with source locations so you can open the relevant lines.

**Prototype · Go and Markdown · saved files only.** No model, hosted service or database is required. Go identity comes from `gopls`. The research graph lives in a separate module.

## Try it in this checkout

Use a trusted checkout. The module targets Go 1.25 and was tested with Go 1.27.3. For Go queries put `gopls` on PATH and have your module dependencies available locally. The tested version was v0.24.0. Markdown queries work without `gopls`.

```sh
go build -o bin/contextmap .
bin/contextmap -scope .zazz/project find "release gates"
bin/contextmap -scope .zazz/project in "release gates"
bin/contextmap -scope .zazz/project follow "project guide" "release gates"
bin/contextmap definition main.go:70:14
bin/contextmap references main.go:70:14
```

The Go example points at `build` in this revision. Positions are one-based lines and UTF-8 byte columns. Use the identifier's current position after edits.

For another project, run the binary by absolute path from its root. Start with `-scope AGENTS.md` or a small set of documents. For Go, work from one module root and include `go.mod`, its sources, tests and all relevant callers. The default `.` selects **top-level files only**. Named directories recurse. There is no repository-wide daemon.

## Reuse a session

```sh
printf '%s\n' '[{"id":"a","op":"find","query":"release gates"},{"id":"b","op":"in","query":"release gates"}]' \
  '[{"id":"c","op":"definition","query":"main.go:70:14"}]' | bin/contextmap -scope .,.zazz/project batch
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

## For coding agents

Use the [client guide](docs/agents.md) for Claude Code, Codex, Antigravity and Cursor. Each can be piloted with the same short instruction in a terminal-enabled session. Client configuration and MCP are outside this prototype.

## Development

```sh
go test -race ./...
go vet ./...
```

The [test guide](.zazz/standards/testing.md) also covers the separate [historical experiments](research/README.md). See the [living vision](.zazz/project/vision.md), [project guide](.zazz/project/README.md), [architecture](.zazz/architecture/README.md), [proposals](.zazz/proposals/README.md) and [learnings](.zazz/learnings/README.md). Earlier experiments measured navigation throughput. End-to-end agent time and model input savings remain open questions.

Distributed under the [GNU GPL v3](LICENSE). [Source and adaptations](NOTICE.md).

## Private projects

Run the standalone executable from a private or commercial checkout. No embedding is required. Running it alone does not require publishing the files you search. See [GPLv3 section 2](LICENSE#L154). Distributing Contextmap, modified versions or combined software raises separate licensing questions.

Contextmap itself needs no hosted model. Your coding client may send commands, filenames, headings or excerpts to a provider. Check that client's data settings before using private material.
