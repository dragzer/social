# Deployment and standalone run (social login)

**English** | [中文](../../zh/deploy/README.md)

`social` is a compile-time plugin: it has no separate process and is assembled with the
`dragzer/system` host into the same `admin-api` / `jobs-runner` binaries. This directory
describes the minimal "host + this plugin" standalone run.

## One-command local stack

Prerequisites: Linux or WSL2, Docker Engine + Compose, Go, Git, Node/pnpm.

```bash
bash deploy/run.sh
```

Steps:

1. Clone (or reuse) `https://github.com/dragzer/system.git` (default `main`) and
   `https://github.com/dragzer/build.git` (default `v0.1.5`) into `.dragz-work/`;
2. Build the `dzb` CLI from the build checkout;
3. Assemble a staging workspace (host + this plugin) with `dzb assemble`;
4. Call `dragzer/build`'s `deploy/scripts/deploy.sh` with `WORKSPACE_DIR` set to the staging
   tree to start postgres / redis / admin-api / jobs-runner / admin-web.

Environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `DRAGZ_WORK_DIR` | `<repo>/.dragz-work` | Scratch directory (host/build checkouts and staging) |
| `DRAGZ_SYSTEM_REPO` | `https://github.com/dragzer/system.git` | Host repository URL |
| `DRAGZ_SYSTEM_REF` | `main` | Host branch/tag |
| `DRAGZ_BUILD_REPO` | `https://github.com/dragzer/build.git` | Build/release repository URL |
| `DRAGZ_BUILD_REF` | `v0.1.5` | Build/release branch/tag |

After startup, open "Platform → Plugins → social → Install", select the vendors and enable the plugin.

## Production deployment

Production builds go through `dragzer/build`: assemble the staging workspace first, then use it
as the build context for images and release bundles. See [`dragzer/build`](https://github.com/dragzer/build)
`docs/deploy.md` and `docs/release.md`.
