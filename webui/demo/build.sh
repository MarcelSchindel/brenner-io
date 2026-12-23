#!/bin/sh
# Builds the online demo: the web interface plus demo.js. Usage: webui/demo/build.sh <target folder>
set -eu
here=$(cd "$(dirname "$0")" && pwd)
target=${1:?target folder missing}
mkdir -p "$target"
cp -R "$here/../ui/." "$target/"
cp "$here/demo.js" "$target/"
sed -i 's#<script src="app.js" type="module"></script>#<script src="demo.js" type="module"></script>\n&#' "$target/index.html"
grep -q 'src="demo.js"' "$target/index.html"
