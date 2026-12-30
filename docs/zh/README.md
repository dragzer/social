# dragzer/social

[English](../en/README.md) | **中文**

dragz 社交登录插件（`social`，版本 0.1.0）。

- 插件 ID：`social`
- 名称：社交登录
- 说明：后台管理员与会员端的 OAuth2/OIDC 登录方式（启用时选择开放的厂商）
- 依赖：`system`（宿主引擎内置）
- 宿主仓库：[dragzer/system](https://github.com/dragzer/system)

## 界面预览

| 社交配置 | 新增社交配置 |
| --- | --- |
| ![社交配置](../../images/cn/01-social-config.png) | ![新增社交配置](../../images/cn/02-social-provider-form.png) |

| 社交绑定 | 社交登录 |
| --- | --- |
| ![社交绑定](../../images/cn/03-social-bindings.png) | ![社交登录](../../images/cn/04-social-login.png) |

## 目录

```
manifest.json                 插件元数据
server/                       后端插件源码、迁移与 Go 测试
admin/                        管理端前端资源（暂无页面组件，社交配置页/登录页/绑定页由宿主提供）
admin/locales/                中英文文案片段
admin/page-map.json           管理端路由映射（空数组）
docs/{zh,en}/docs/            功能说明与安装配置
docs/{zh,en}/deploy/          独立运行与部署
images/en/ images/cn/         中英文文档截图（admin 截图平铺，同 system 规范）
../build/deploy/dev-cli/plugin-run.sh   独立运行/部署脚本
.github/workflows/ci.yml      插件 CI
```

## 安装到宿主

```bash
dzb validate -dir . -system /path/to/system
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
```

编译并重启宿主后在「平台管理 → 插件管理 → social」安装插件，再在启用时勾选要开放的厂商。

## 独立运行

```bash
bash ../build/deploy/dev-cli/plugin-run.sh social
```

详见 [docs/README.md](docs/README.md)、[deploy/README.md](deploy/README.md) 与 [功能说明](docs/feature.md)。

## 许可证

MIT，见 [LICENSE](../../LICENSE)。
