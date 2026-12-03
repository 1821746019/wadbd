#!/bin/sh
set -eu
if [ "$#" != 2 ]; then
    printf 'Usage: sh scripts/package.sh <revision> <output.zip>\n' >&2
    exit 2
fi

git archive --format=zip --output="$2" "$1" -- \
    LICENSE META-INF action.sh customize.sh module.prop post-fs-data.sh service.sh system uninstall.sh webroot
