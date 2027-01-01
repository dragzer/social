# dragzer/social

[English](docs/en/README.md) | **中文**

dragz 社交登录插件（`social`，版本 0.1.0）。

- 插件 ID：`social`
- 名称：社交登录 / Social Login
- 说明：后台管理员与会员端的 OAuth2/OIDC 登录方式（启用时选择开放的厂商） / OAuth2/OIDC sign-in for administrators and members (choose providers at enable time)
- 依赖：`system`（宿主引擎内置）
- 宿主仓库：[dragzer/system](https://github.com/dragzer/system)

## 职责边界

- **本插件声明**：11 个 OAuth/OIDC provider（`apple`、`dingtalk`、`feishu`、`github`、`gitlab`、`google`、`wechat`、`wecom`、`wechat_mini`、`wechat_mp`、`douyin`），通过 `plugin.AuthProviderContributor` 注册。按适用账号分三档：双端 `both` 为 `apple`、`github`、`gitlab`、`google`、`wechat`；仅管理后台 `admin` 为 `dingtalk`、`feishu`、`wecom`；仅会员端 `member` 为 `wechat_mini`、`wechat_mp`、`douyin`。启用时由管理员勾选开放的厂商，结果写入 `sys_config` 的 `social.enabledProviders`。
- **宿主提供**：`platform/oauth` 安全原语与厂商默认端点、`/api/system/auth-providers/catalog`、社交配置页、登录页、OAuth 登录/绑定/解绑接口与审计。

## 界面预览

| 社交配置 | 新增社交配置 |
| --- | --- |
| ![社交配置](images/cn/01-social-config.png) | ![新增社交配置](images/cn/02-social-provider-form.png) |

| 社交绑定 | 社交登录 |
| --- | --- |
| ![社交绑定](images/cn/03-social-bindings.png) | ![社交登录](images/cn/04-social-login.png) |

## 目录

```
manifest.json                 插件元数据
server/                       后端插件源码、迁移与 Go 测试
admin/                        管理端前端资源（暂无页面组件，社交配置页/登录页/绑定页由宿主提供）
admin/locales/                中英文文案片段
admin/page-map.json           管理端路由映射（空数组）
docs/{zh,en}/                 中英文插件文档
images/en/ images/cn/         中英文文档截图（admin 截图平铺，同 system 规范）
.github/workflows/ci.yml      插件 CI（调用 dragzer/build 的 plugin-ci.yml）
```

## 安装到宿主

使用 `dragzer/build` 仓的 `dzb` CLI 装配到宿主 staging 工作区：

```bash
dzb validate -dir . -system /path/to/system
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
# 然后编译 /tmp/staging/server、重启服务，安装 social 并在启用时勾选厂商
```

`server/migrations/001_init.sql` 在安装时幂等地为 `sys_social_provider` 补上 `plugin_id` 列、索引与唯一约束并认领历史行，同时写入 `social.enabledProviders` 默认空列表（fail closed）；`server/migrations/002_dual_surface_providers.sql` 把存量双端厂商（`apple`、`github`、`gitlab`、`google`、`wechat`）的 `user_type` 从 `admin` 更新为 `both`。

## 独立运行与部署

插件编译进宿主二进制，因此「单独运行插件」= 宿主 + 本插件的最小栈。在仓库家族工作区（`system/`、`build/` 与本插件仓库同级检出）里用 `build` 仓的 `dev` CLI 启动（zero-copy devgen，无需先 `dzb assemble`）：

```bash
cd ../build
go build -o bin/dev ./cmd/dev          # 需要 PATH 中有 air：go install github.com/air-verse/air@v1.61.7
./bin/dev up --plugin social all        # 首次：起 postgres/redis + 迁移 + 渲染配置 + 全部服务
./bin/dev up --plugin social            # 日常：只起服务（Go 由 air、前端由 Vite 热重载）
```

（Windows 下可执行文件为 `bin/dev.exe`。）不带 `--plugin` 时默认装载工作区下全部已发现插件（`system` 始终包含）；`--plugin` 只缩小本次运行范围，不会写入配置。启动后用平台超管登录「平台管理 → 插件管理」启用插件；日志在 `build/.dev/logs/`（`./bin/dev logs -f` 跟踪，`./bin/dev status` 查看状态）。生产部署见 [deploy/README.md](docs/zh/deploy/README.md)。

## 许可证

MIT，见 [LICENSE](LICENSE)。
