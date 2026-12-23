#!/usr/bin/env bash
# Inspect only indexed files. Keep local scratch, caches and Git metadata out.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
mkdir "$scratch/tree"
git checkout-index --all --prefix="$scratch/tree/"
go build -o "$scratch/mdlint" ./tools/mdlint
(cd "$scratch/tree" && "$scratch/mdlint" -all .)
