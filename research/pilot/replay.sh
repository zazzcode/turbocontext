#!/bin/sh
set -eu
umask 077
root=$(pwd -P)
lab=$root/.zazz/ephemeral/context-graph
clone="${GRAPHIFY_ROOT:?}"
out=$lab/run/$1
mkdir "$out"
mkdir "$out/home"
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOTELEMETRY=off
export GOPATH="$(go env GOPATH)" GOMODCACHE="$(go env GOMODCACHE)" GOCACHE="$(go env GOCACHE)"
(cd "$lab/freeze" && shasum -a 256 -c lock.sha256)
(cd "$lab" && go build -trimpath -o "$out/pilot" . && go build -trimpath -o zazz-index-discover ./worker && shasum -a 256 *.go component.py worker/*.go go.mod go.sum zazz-index-discover "$out/pilot" > "$out/build.sha256")
"$out/pilot" "$clone" "$out/home" > "$out/results.json" 2> "$out/progress.log"
