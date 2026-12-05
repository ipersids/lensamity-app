#!/usr/bin/env bash
root="${CLAUDE_PROJECT_DIR:-$(pwd)}"
f=$(jq -r '.tool_response.filePath // .tool_input.file_path // empty')
[ -n "$f" ] && [ -f "$f" ] || exit 0

case "$f" in
  "$root"/client-web/*)
    cd "$root/client-web" && node_modules/.bin/biome check --write --files-ignore-unknown=true --no-errors-on-unmatched "$f" ;;
  "$root"/neon/*.ts|"$root"/neon.ts)
    cd "$root" && node_modules/.bin/biome check --write "$f" ;;
  *.go)
    gofmt -w "$f" ;;
esac
