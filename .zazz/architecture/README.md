# Architecture

TurboContext has a local, process-scoped index. One worker serves a fixed root and selection. It can answer document questions with no Go tools on PATH. A Go request lazily starts gopls in that module. No database or network listener is part of the CLI.

```text
single command or JSON arrays
       |
  scope and snapshot  <---------- saved paths and bytes
       |
  batch coordinator
       +-- Markdown sections, term postings, explicit links
       +-- language resolver -> gopls over stdio
       |
  recheck snapshot -> publish in order or discard and retry
```

| Concern | Source | Design |
|---|---|---|
| Command, ordering and retries | [main.go](../../main.go) | [Worker lifecycle](worker.md) |
| Scope and file limits | [snapshot.go](../../snapshot.go) | [CLI contract](../../docs/cli.md) |
| Heading lookup and links | [markdown.go](../../markdown.go) | [Content and languages](adapters.md) |
| Language boundary | [backend.go](../../backend.go) | [Content and languages](adapters.md) |
| Go transport and coordinates | [server.go](../../server.go) and [positions.go](../../positions.go) | [Worker lifecycle](worker.md) |

Keep [historical research](../../research/README.md) in its nested module. The root command does not link the graph experiments, Graphify or a tokenizer. The [client proposal](../proposals/002-agent-integration.md) describes a possible transport extension.
