# Deployment and standalone run (social login)

**English** | [中文](../../zh/deploy/README.md)

`social` is a compile-time plugin: it has no separate process and is assembled with the
`dragzer/system` host into the same `admin-api` / `jobs-runner` binaries. This guide covers
the minimal "host + this plugin" setup.

## Local development

From the repository-family workspace (`system/`, `build/` and this plugin checkout side by side), start the full local stack through the `build` repository's `dev` CLI (zero-copy devgen, Go hot-reloaded by air, frontend by Vite):

```bash
cd ../build
go build -o bin/dev ./cmd/dev          # requires air on PATH: go install github.com/air-verse/air@v1.61.7
./bin/dev up --plugin social all        # first run: postgres/redis + migrations + rendered config + all services
./bin/dev up --plugin social            # daily: services only
```

Prerequisites:

| Dependency | Notes |
| --- | --- |
| Docker Engine + Compose | `dev` runs `postgres:16-alpine` and `redis:7.4-alpine` in containers |
| Go | Version declared in `system/server/go.mod`; builds `dev`, `dzb` and the host services |
| air | `go install github.com/air-verse/air@v1.61.7`, hot-reloads the Go services |
| Node.js 22 + pnpm 12 | Admin frontend Vite dev server |

Without `--plugin` every discovered plugin in the workspace is loaded (`system` is always included); `--plugin` only narrows this run and is not persisted. Use `./bin/dev status`, `./bin/dev logs -f` (files under `build/.dev/logs/`) and `./bin/dev down` (`down all` also stops infra). On Windows the binary is `bin/dev.exe`.

## Production deployment

Production builds go through `dragzer/build`: assemble the staging workspace first, then use it as the build context for images and release bundles. The assembly entry point is `dzb assemble` (the host's legacy scripts are no longer used):

```bash
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
WORKSPACE_DIR=/tmp/staging bash /path/to/build/deploy/scripts/deploy.sh --prod --tag vX.Y.Z
```

For release, bundle, k3s manifests and secrets, see `docs/en/docs/deploy.md` and `docs/en/docs/release.md` in [`dragzer/build`](https://github.com/dragzer/build).
