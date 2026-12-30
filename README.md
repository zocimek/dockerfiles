# dockerfiles

Container images built on GitHub-hosted runners and pushed to `ghcr.io/zocimek/<image>`.

Each image lives in `apps/<image>/` with a `Dockerfile`, a `docker-bake.hcl` that holds its versions, and a
`container_test.go`. Pull requests build and test the changed images; pushes to `main` also publish them.

| Image | Path | Purpose |
|---|---|---|
| `ghcr.io/zocimek/cezar` | [`apps/cezar/`](apps/cezar) | [cezar](https://github.com/open-mercato/cezar) cockpit with Claude Code, Codex and a mise-managed toolchain |
| `ghcr.io/zocimek/homebox-mcp` | [`apps/homebox-mcp/`](apps/homebox-mcp) | [homebox-mcp](https://github.com/dgahagan/homebox-mcp) from PyPI, an MCP server for Homebox |

## cezar

Tools are pinned in [`apps/cezar/mise.toml`](apps/cezar/mise.toml) and installed system-wide. A repository's own
`mise.toml` takes precedence inside its checkout; missing versions are installed on first use into the
work volume.

Renovate merges minor and patch updates of cezar by itself, three days after their release and only if the
image tests pass. Other updates wait for review.

Claude Code and Codex have no pinned version: every build installs their newest release that is at least three
days old ([`versions.sh`](apps/cezar/versions.sh)). To update them without a new cezar version, run the build by hand:

```bash
gh workflow run build.yaml -R zocimek/dockerfiles
```

## homebox-mcp

The version lives only in [`pyproject.toml`](apps/homebox-mcp/pyproject.toml), locked with hashes in `uv.lock`;
[`versions.sh`](apps/homebox-mcp/versions.sh) turns it into the image tag. Renovate updates wait for review: read the
upstream diff first, because a new version can change what the tools do.

The test fails when a tool in its `requiredTools` list is missing.

## Build and test locally

```bash
export $(apps/cezar/versions.sh)
(cd apps/cezar && GITHUB_TOKEN=$(gh auth token) docker buildx bake)
go test -count=1 -v ./apps/cezar/...
```

For another image, replace `cezar`; only cezar needs `GITHUB_TOKEN`.
