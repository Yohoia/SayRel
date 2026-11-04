#!/bin/sh
# Launch the bundle through LaunchServices so macOS attributes privacy
# permissions to SayRel, rather than to the terminal or coding agent.
set -eu

project_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
app_path="$project_dir/build/darwin-arm64/SayRel.app"
if [ ! -d "$app_path" ]; then
    echo "Build SayRel first: GOCACHE=/private/tmp/mygo-sayrel-gocache go tool mygo build" >&2
    exit 1
fi

exec /usr/bin/open -n -a "$app_path" --env SAYREL_SHOW_HUB=1
