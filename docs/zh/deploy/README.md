# 部署与独立运行（社交登录）

[English](../../en/deploy/README.md) | **中文**

`social` 是编译期插件：它没有独立进程，最终会与 `dragzer/system` 宿主一起装配、编译成同一个
`admin-api` / `jobs-runner` 二进制。因此本目录提供「宿主 + 本插件」的最小独立运行方式。

## 一键启动本地全栈

前置条件：Linux 或 WSL2、Docker Engine + Compose、Go、Git、Node/pnpm。

```bash
bash deploy/run.sh
```

执行流程：

1. 克隆（或复用）`https://github.com/dragzer/system.git`（默认 `main`）与
   `https://github.com/dragzer/build.git`（默认 `v0.1.5`）到 `.dragz-work/`；
2. 用 build 仓源码编译 `dzb` CLI；
3. `dzb assemble` 生成 staging 工作区（宿主 + 本插件）；
4. 以该 staging 工作区为 `WORKSPACE_DIR` 调用 build 仓 `deploy/scripts/deploy.sh`，启动
   postgres / redis / admin-api / jobs-runner / admin-web。

可选环境变量：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DRAGZ_WORK_DIR` | `<本仓库>/.dragz-work` | 临时工作目录（宿主/构建仓检出与 staging） |
| `DRAGZ_SYSTEM_REPO` | `https://github.com/dragzer/system.git` | 宿主仓库地址 |
| `DRAGZ_SYSTEM_REF` | `main` | 宿主分支/标签 |
| `DRAGZ_BUILD_REPO` | `https://github.com/dragzer/build.git` | 构建/发布仓地址 |
| `DRAGZ_BUILD_REF` | `v0.1.5` | 构建/发布仓分支/标签 |

启动后在「平台管理 → 插件管理 → social → 安装」勾选厂商并启用。

## 生产部署

生产构建统一走 `dragzer/build` 仓：先装配 staging 工作区，再以该工作区作为构建上下文构建镜像、
打包发布 bundle。详见 [`dragzer/build`](https://github.com/dragzer/build) 的
`docs/deploy.md` 与 `docs/release.md`。
