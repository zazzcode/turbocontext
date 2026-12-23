# Historical research sources

These files preserve the local experiments that preceded TurboContext. The root command is the portable prototype's successor. It builds independently of this nested module.

| Directory | Purpose |
|---|---|
| [pilot](pilot/freeze/protocol.md) | Named tests, direct routes, lightweight Go graph, Graphify component and scoring |
| [contracts](contracts/freeze/protocol.md) | Contract retrieval, ambiguity, link ownership and edit scenarios |
| [reuse](reuse/freeze/protocol.md) | Shared gopls, concurrency, invalidation and peer edits |
| [reuse/markdown](reuse/markdown/protocol.md) | Markdown direct and indexed link controls |
| [reuse/lookup](reuse/lookup) | Original repository-specific lookup command |

The [scorecards](../.zazz/evaluation/token-efficiency-results.md) and [manifest fingerprints](../.zazz/learnings/token-efficiency/evidence.md) describe the trials. Protocols retain their original working directories. A few paths are now parameters. The pilot and contracts bridges use `GRAPHIFY_ROOT` and the pinned lookup reads `ZAZZLES_RESEARCH_ROOT`. The optional lookup integration test skips without its assigned historical checkout. The Python bridges only connect to a separately provided local Graphify checkout. Graphify is not shipped.

## Check the sources

With the module dependencies already cached, run from this directory.

```sh
GOPROXY=off go test -race ./...
GOPROXY=off go vet ./...
```

These are source tests. Replaying the old benchmark commands requires the original Zazzles tree, pinned inputs, local tools and private grading data. Absolute paths, raw logs and private keys have been withheld. Preserve those boundaries. Use [public synthetic fixtures](../testdata/portable) for regression checks and [fresh cases](../.zazz/learnings/pilots/README.md) for new claims.

The archived shell drivers assume the original experiment layout and private manifests. Machine-specific locations now use environment variables including `ZAZZLES_COMMON_DIR`. Trailing blank lines were normalized during import. Original manifest digests refer to the archived inputs. The scripts are retained for methodology review. Do not run them as setup scripts in a new checkout.
