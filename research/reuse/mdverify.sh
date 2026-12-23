#!/bin/sh
set -eu
d=.zazz/ephemeral/context-graph/reuse/mdfreeze
(cd "$d" && echo '3c3108dddd02a3cbc941322c9c59be12d8ca4ede21edfb91c94ef9a7a4ab9b16  lock.sha256' | shasum -a 256 -c - && shasum -a 256 -c lock.sha256)
git ls-files -s -- '.zazz/standards/*.md' '.zazz/docs/*.md' '.zazz/architecture/*.md' 'docs/*.md' README.md AGENTS.md | grep -v '	docs/samples/' | cmp - "$d/manifest"
cut -f2 "$d/manifest" | git hash-object --stdin-paths | paste - "$d/manifest" | awk '$1!=$3||$2!="100644"{exit 1}END{if(NR!=159)exit 1}'
