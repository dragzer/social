# 部署与独立运行（社交登录）

[English](../../en/deploy/README.md) | **中文**

`social` 是编译期插件：它没有独立进程，最终会与 `dragzer/system` 宿主一起装配、编译成同一个
`admin-api` / `jobs-runner` 二进制。因此本目录说明「宿主 + 本插件」的最小运行方式。

## 本地开发运行

在仓库家族工作区（`system/`、`build/` 与本插件仓库同级检出）里用 `build` 仓的 `dev` CLI 启动完整本地栈（zero-copy devgen，Go 由 air 热重载、前端由 Vite 热更新）：

```bash
cd ../build
go build -o bin/dev ./cmd/dev          # 需要 PATH 中有 air：go install github.com/air-verse/air@v1.61.7
./bin/dev up --plugin social all        # 首次：起 postgres/redis + 迁移 + 渲染配置 + 全部服务
./bin/dev up --plugin social            # 日常：只起服务
```

前置依赖：

| 依赖 | 说明 |
| --- | --- |
| Docker Engine + Compose | `dev` 用容器运行 `postgres:16-alpine` 与 `redis:7.4-alpine` |
| Go | 与 `system/server/go.mod` 声明版本一致，用于编译 `dev`、`dzb` 与宿主服务 |
| air | `go install github.com/air-verse/air@v1.61.7`，负责 Go 服务热重载 |
| Node.js 22 + pnpm 12 | 管理端前端 Vite 开发服务器 |

不带 `--plugin` 时默认装载工作区下全部已发现插件（`system` 始终包含）；`--plugin` 只缩小本次运行范围，不会写入配置。`./bin/dev status` 查看状态，`./bin/dev logs -f` 跟踪日志（日志文件在 `build/.dev/logs/`），`./bin/dev down` 停止服务（`down all` 连基础设施一起停）。Windows 下可执行文件为 `bin/dev.exe`。

## 生产部署

生产构建统一走 `dragzer/build` 仓：先装配 staging 工作区，再以该工作区作为构建上下文构建镜像、
打包发布 bundle。装配入口是 `dzb assemble`（不再使用宿主旧脚本）：

```bash
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
WORKSPACE_DIR=/tmp/staging bash /path/to/build/deploy/scripts/deploy.sh --prod --tag vX.Y.Z
```

发布、bundle、k3s 清单与密钥说明见 [`dragzer/build`](https://github.com/dragzer/build)
的 `docs/zh/docs/deploy.md` 与 `docs/zh/docs/release.md`。
