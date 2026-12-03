#!/bin/sh
set -eu
if [ "$#" != 2 ]; then
    printf 'Usage: sh scripts/package.sh <revision> <output.zip>\n' >&2
    exit 2
fi

case "$2" in
    /*|[A-Za-z]:/*) output=$2 ;;
    *) output=$PWD/$2 ;;
esac
build=$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/wadbd-build.XXXXXX")
trap 'rm -rf "$build"' EXIT
git archive --format=tar "$1" -- \
    LICENSE META-INF action.sh customize.sh module.prop post-fs-data.sh service.sh system uninstall.sh webroot go.mod cmd \
    > "$build/source.tar"
tar -x -C "$build" < "$build/source.tar"
rm "$build/source.tar"
mkdir "$build/bin"
(cd "$build" && GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o bin/wadbd-relay ./cmd/wadbd-relay)
rm -rf "$build/cmd" "$build/go.mod"
if command -v cygpath >/dev/null 2>&1; then
    build=$(cygpath -am "$build")
    output=$(cygpath -am "$output")
fi
python "$(dirname "$0")/zip-module.py" "$build" "$output"
