# dockerfiles

Container images built on GitHub-hosted runners and pushed to `ghcr.io/zocimek/<image>`.

Each image lives in `apps/<image>/` with a `Dockerfile`, a `docker-bake.hcl` that holds its versions, and a
`container_test.go`. Pull requests build and test the changed images; pushes to `main` also publish them.

| Image | Path | Purpose |
|---|---|---|
| `ghcr.io/zocimek/cezar` | [`apps/cezar/`](apps/cezar) | [cezar](https://github.com/open-mercato/cezar) cockpit with Claude Code, Codex and a mise-managed toolchain |

## cezar

Tools are pinned in [`apps/cezar/mise.toml`](apps/cezar/mise.toml) and installed system-wide. A repository's own
`mise.toml` takes precedence inside its checkout; missing versions are installed on first use into the
work volume.

Renovate merges minor and patch updates of cezar, Claude Code and Codex by itself, three days after their
release and only if the image tests pass. Other updates wait for review.

## Build and test locally

```bash
(cd apps/cezar && GITHUB_TOKEN=$(gh auth token) docker buildx bake)
go test -v ./apps/cezar/...
```
