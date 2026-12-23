#!/bin/sh
. .zazz/ephemeral/context-graph/links/env.sh
case "$1" in ""|*[!a-zA-Z0-9_-]*) exit 2;; esac
out="$trial/run/$1"
mkdir "$out"
sh "$trial/verify.sh" > "$out/before.log"
(
 cd "$trial"
 go build -o "$out/bench" .
 go build -o "$out/score" ./cmd/score
 shasum -a 256 *.go cmd/score/*.go bridge.py go.mod go.sum "$out/bench" "$out/score" > "$out/build.sha256"
)
gopls definition audit/internal/run/detect_test.go:116:2 > "$out/warm.log"
"$out/bench" real "$out" > "$out/raw.jsonl" 2> "$out/progress.log"
sh "$trial/verify.sh" > "$out/after.log"
"$out/bench" peer "$out" > "$out/peer.jsonl" 2> "$out/peer.log"
sh "$trial/verify.sh" > "$out/post-peer.log"
"$out/score" "$out" "$out/peer.jsonl" > "$out/scores.md"
(cd "$trial" && shasum -a 256 -c "$out/build.sha256")
