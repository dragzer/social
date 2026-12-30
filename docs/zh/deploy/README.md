# 部署与独立运行（社交登录）

[English](../../en/deploy/README.md) | **中文**

`social` 是编译期插件：它没有独立进程，最终会与 `dragzer/system` 宿主一起装配、编译成同一个
`admin-api` / `jobs-runner` 二进制。因此本目录提供「宿主 + 本插件」的最小独立运行方式。

## 一键启动本地全栈

前置条件：同级目录检出 `dragzer/system` 与 `dragzer/build`，且已安装 Linux/WSL2、Docker Engine + Compose、Go 与 Node/pnpm（镜像构建会编译前端）。

```bash
bash ../build/deploy/dev-cli/plugin-run.sh social
```

执行流程：

1. 复用同级 `../system` 与 `../build` 检出（可用环境变量覆盖路径）；
2. 优先复用 `build/bin/dzb[.exe]`，缺失时由 build 仓源码编译 `dzb` CLI；
3. `dzb assemble` 生成 staging 工作区（宿主 + 本插件 + build 部署资产）；
4. 以该 staging 工作区为 `WORKSPACE_DIR` 调用 `build/deploy/scripts/deploy.sh`，启动
   postgres / redis / admin-api / jobs-runner / admin-web。

可选环境变量：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `DRAGZ_WORK_DIR` | `<本仓库>/.dragz-work` | staging 临时工作目录 |
| `STACK_ROOT` / `DRAGZ_SYSTEM_DIR` | `../system` | 宿主源码检出路径 |
| `DRAGZ_BUILD_DIR` | `../build` | build 仓检出路径 |
| `DRAGZ_DZB_BIN` | `build/bin/dzb[.exe]` 或自动构建 | 指定 dzb 二进制 |

`plugin-run.sh` 的额外参数会透传给 build 仓 `deploy/scripts/deploy.sh`，例如跳过镜像构建直接启动：

```bash
bash ../build/deploy/dev-cli/plugin-run.sh social --no-build
```
## 生产部署

生产构建统一走 `dragzer/build` 仓：先装配 staging 工作区，再以该工作区作为构建上下文构建镜像、
打包发布 bundle。详见 [`dragzer/build`](https://github.com/dragzer/build) 的
`docs/deploy.md` 与 `docs/release.md`。
