#!/bin/sh
. .zazz/ephemeral/context-graph/reuse/env.sh
case "$1" in ""|*[!a-zA-Z0-9_-]*) exit 2;; esac
out="$trial/run/$1"
mkdir "$out"
sh "$trial/verify.sh" > "$out/pre.log"
(cd "$trial"; go build -o "$out/reuse" .; shasum -a 256 *.go go.mod go.sum "$out/reuse" > "$out/build.sha256")
for mode in real peer; do
 "$out/reuse" "$mode" "$out" > "$out/$mode.jsonl" 2> "$out/$mode.log"
 sh "$trial/verify.sh" > "$out/$mode-verified.log"
done
sh "$trial/mdverify.sh" > "$out/markdown-pre.log"
(cd "$trial"; go build -o "$out/md" ./markdown; go build -o "$out/final" ./cmd/score)
"$out/md" > "$out/md.jsonl"
sh "$trial/mdverify.sh" > "$out/markdown-post.log"
"$out/final" "$out" > "$out/report.txt"
