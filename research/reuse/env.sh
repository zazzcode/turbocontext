set -eu
umask 077
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOWORK=off GOTELEMETRY=off GOVCS='*:off' GOFLAGS=-mod=readonly
export GOPATH="$(go env GOPATH)" GOMODCACHE="$(go env GOMODCACHE)"
root="$PWD"; lab="$root/.zazz/ephemeral/context-graph"; trial="$lab/reuse"; export GOCACHE="$trial/cache" HOME="$trial/home" XDG_CACHE_HOME="$trial/home"
export GOPACKAGESDRIVER=off GOPLSCACHE="$trial/cache-lsp" TMPDIR="$trial/tmp"
