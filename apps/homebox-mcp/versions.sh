#!/usr/bin/env bash
# Prints the homebox-mcp version pinned in pyproject.toml, which Renovate updates with uv.lock.
set -euo pipefail

version=$(sed -nE 's/^dependencies = \["homebox-mcp==([0-9.]+)"\]$/\1/p' "$(dirname "$0")/pyproject.toml")
[ -n "$version" ] || { echo "homebox-mcp version not found in pyproject.toml" >&2; exit 1; }
echo "HOMEBOX_MCP_VERSION=$version"
