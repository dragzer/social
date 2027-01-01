# 社交登录插件文档

[English](../../en/docs/README.md) | **中文**

社交登录插件（`social`）声明 11 个 OAuth/OIDC provider（双端 `both`：`apple`、`github`、`gitlab`、`google`、`wechat`；仅管理后台 `admin`：`dingtalk`、`feishu`、`wecom`；仅会员端 `member`：`wechat_mini`、`wechat_mp`、`douyin`），并在启用时由管理员勾选开放的厂商；OAuth 登录、绑定、解绑、审计与配置界面由 `dragzer/system` 宿主提供。

- 插件 ID：`social`
- 名称：社交登录 / Social Login（`manifest.json` 的 `name` / `nameEn`）
- 版本：`0.1.0`
- 引擎兼容：`>=1.0.0 <2.0.0`
- 依赖插件：`system`
- 宿主仓库：<https://github.com/dragzer/system>

## 1. 安装

```bash
dzb validate -dir . -system /path/to/system
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
cd /tmp/staging/server && go build ./...
```

本插件的 `server/migrations/001_init.sql` 在安装时幂等地为 `sys_social_provider` 增加 `plugin_id` 列、索引与唯一约束并认领历史行，同时种子化 `social.enabledProviders`（默认 `[]`，fail closed）；`server/migrations/002_dual_surface_providers.sql` 把存量双端厂商的 `user_type` 从 `admin` 更新为 `both`。

重新编译并重启 admin-api / jobs-runner 后，用平台超管登录：

1. 打开「平台管理 → 插件管理」（`/platform/plugins`）；
2. 找到 `social`，点击安装，再在启用弹窗中勾选要开放的厂商；
3. 未勾选的厂商不会出现在配置页、下拉筛选、登录页和 `/api/system/auth-providers/catalog`。

## 2. 启用与停用

- 停用后该插件贡献的 provider 全部从 catalog 与登录入口消失，已保存的 `sys_social_provider` 配置数据保留；
- `Meta.NoUninstall = true`：可停用但不可卸载，避免误删第三方身份绑定数据。

## 3. 独立运行与部署

插件编译进宿主二进制，因此「单独运行插件」= 宿主 + 本插件的最小栈。在仓库家族工作区（`system/`、`build/` 与本插件仓库同级检出）里用 `build` 仓的 `dev` CLI 启动（zero-copy devgen，无需先 `dzb assemble`）：

```bash
cd ../build
go build -o bin/dev ./cmd/dev          # 需要 PATH 中有 air：go install github.com/air-verse/air@v1.61.7
./bin/dev up --plugin social all        # 首次：起 postgres/redis + 迁移 + 渲染配置 + 全部服务
./bin/dev up --plugin social            # 日常：只起服务（Go 由 air、前端由 Vite 热重载）
```

（Windows 下可执行文件为 `bin/dev.exe`。）不带 `--plugin` 时默认装载工作区下全部已发现插件（`system` 始终包含）；`--plugin` 只缩小本次运行范围，不会写入配置。启动后用平台超管登录「平台管理 → 插件管理」启用插件；日志在 `build/.dev/logs/`（`./bin/dev logs -f` 跟踪，`./bin/dev status` 查看状态）。生产部署见 [deploy/README.md](../deploy/README.md)。


## 4. 开发与 CI

- 后端测试：装配进 staging 后在其 `server/` 执行 `go test ./plugins/social/...`
- CI（`.github/workflows/ci.yml`）：调用 `dragzer/build` 的 `.github/workflows/plugin-ci.yml`（固定 tag），完成 `validate`、装配（含测试）、导入边界检查、`go build` / `go vet` / `go test -race`（插件包与菜单权限文案覆盖）、前端 typecheck / i18n key 检查 / Vitest 测试。

## 5. 功能说明

完整功能、接口与配置说明见 [feature.md](feature.md)。
