#!/usr/bin/env bash
# Prints NAME=version for the agents: the newest stable release at least three days old.
set -euo pipefail

resolve() {
  curl -fsS --retry 3 "https://registry.npmjs.org/$2" | jq -er --arg name "$1" '
    (now - 3 * 86400) as $cutoff
    | .versions as $published
    | [.time | to_entries[]
        | select(.key | test("^[0-9]+\\.[0-9]+\\.[0-9]+$"))
        | select($published[.key] and ($published[.key].deprecated | not))
        | select((.value | sub("\\.[0-9]+Z$"; "Z") | fromdateiso8601) <= $cutoff)
        | .key]
    | max_by(split(".") | map(tonumber)) // error("no release found")
    | "\($name)=\(.)"'
}

resolve CLAUDE_CODE_VERSION @anthropic-ai/claude-code
resolve CODEX_VERSION @openai/codex
