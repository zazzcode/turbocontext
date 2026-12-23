#!/bin/sh
set -eu
test "$(pwd -P)" = "${ZAZZLES_RESEARCH_ROOT:?}"
test "$(git branch --show-current)" = zazz-context-graph
test "$(git rev-parse HEAD)" = 0a5f6042421947bd59ea2b5b1f3927f6a92b0066
test "$(git rev-parse --git-common-dir)" = "${ZAZZLES_COMMON_DIR:?}"
test -z "$(git status --porcelain -- .zazz/specifications audit agent go.mod go.sum)"
clone="${GRAPHIFY_ROOT:?}"
test "$(git -C "$clone" rev-parse HEAD)" = 2229fd5871a460d383406b889fe3ba1f7108a418
test -z "$(git --no-optional-locks -C "$clone" status --porcelain -- graphify)"
d=.zazz/ephemeral/context-graph
(cd "$d" && shasum -a 256 -c evidence.sha256 && shasum -a 256 -c links/freeze/pilot.sha256)
f="$d/reuse/freeze"
(cd "$f" && echo '1b32fe924f93c673f21d05fd20e568405a67ae54ccb696d2629bf715d7ff090c  lock.sha256' | shasum -a 256 -c - && shasum -a 256 -c lock.sha256)
git ls-files -s -- '.zazz/specifications/*.md' | cmp - "$f/specs"
git ls-files -s -- 'agent/*_test.go' 'audit/*_test.go' | cmp - "$f/tests"
git ls-files -s -- 'agent/*.go' 'audit/*.go' go.mod go.sum | cmp - "$f/go-scope"
for list in specs go-scope; do
 cut -f2 "$f/$list" | git hash-object --stdin-paths | paste - "$f/$list" | awk '$1!=$3||$2!="100644"{exit 1}'
done
echo "Sources verified"

(cd "$d/reuse" && tail -5 freeze/source | shasum -a 256 -c -)
