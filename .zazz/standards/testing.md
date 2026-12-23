# Verification

## Local gates

From a trusted root with Go 1.27.3, gopls v0.24.0 and cached research dependencies, use the following offline commands.

```sh
export GOPROXY=off GOSUMDB=off GOWORK=off GOTOOLCHAIN=local
go build -race -o bin/turbocontext-race .
TURBOCONTEXT_TEST_BIN="$PWD/bin/turbocontext-race" go test -race -count=1 ./...
go vet ./...
(cd research && go test -race ./... && go vet ./...)
git diff --cached --check
bash tools/ci/lint.sh
```

The linter checks the **Git index**. Stage intended files first. For an individual working directory, run `go run ./tools/mdlint -all docs`. The portable tests use two synthetic Go modules and one Markdown-only tree. The historical checkout-specific test needs separate local resources. Record every skipped gate.

## CI selection

The [workflow](../../.github/workflows/ci.yml) checks each PR merge result against its first parent and each push to main or stage against the prior revision. One job reports the result. Every change runs the Zazzles Markdown safety linter across tracked files, including agent skills and guidance. It flags hidden characters, concealed text, common prompt injection patterns and formatting problems. A passing lint cannot establish that content is trustworthy.

A verified Markdown-only diff outside tools, research and test fixtures skips formatting, build, vet and Go tests for the product. The selector and linter themselves are Go commands. New branches, failed comparisons, empty diffs, mixed changes and code renamed to Markdown take the full path. Keep both paths of renames visible.

CI uses the runner's existing Go toolchain. The root targets Go 1.25 or newer. If gopls or Go 1.27.3 is unavailable, CI announces the skipped Go fixture group. Portable Markdown, worker lifecycle, selection and linter tests still run on code changes. Release verification requires the complete local suite, including research checks with cached dependencies. See the [release gates](../project/implementation-plan.md#release-gates).

**Desired ✅** Prove a saved edit invalidates an old citation and verify a direct answer at the new position.

**Not desired ❌** Time only successful warm queries or treat visible text size as agent usage.
