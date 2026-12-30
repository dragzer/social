# Social login plugin documentation

**English** | [中文](../../zh/docs/README.md)

The `social` plugin declares 11 OAuth/OIDC providers (dual surface `both`: `apple`, `github`, `gitlab`, `google`, `wechat`; admin-only `admin`: `dingtalk`, `feishu`, `wecom`; member-only `member`: `wechat_mini`, `wechat_mp`, `douyin`); the administrator selects which vendors to open when enabling the plugin. The OAuth login, binding, unbinding, audit and configuration UI live in the `dragzer/system` host.

- Plugin ID: `social`
- Name: 社交登录 / Social Login (`name` / `nameEn` in `manifest.json`)
- Version: `0.1.0`
- Engine range: `>=1.0.0 <2.0.0`
- Depends on: `system`
- Host repository: <https://github.com/dragzer/system>

## 1. Install

```bash
dzb validate -dir . -system /path/to/system
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
cd /tmp/staging/server && go build ./...
```

This plugin's `server/migrations/001_init.sql` idempotently adds `plugin_id`, its index and uniqueness guard to `sys_social_provider`, adopts legacy rows, and seeds `social.enabledProviders` (default `[]`, fail closed) on install; `server/migrations/002_dual_surface_providers.sql` moves existing dual-surface vendors' `user_type` from `admin` to `both`.

Rebuild and restart admin-api / jobs-runner, then log in as the platform super administrator:

1. Open "Platform → Plugins" (`/platform/plugins`);
2. Find `social`, click install, then choose the vendors to open in the enable dialog;
3. Unselected vendors never appear in the config form, filters, login page or `/api/system/auth-providers/catalog`.

## 2. Enable and disable

- Disabling removes all contributed providers from the catalog and login entry points while preserving saved `sys_social_provider` rows;
- `Meta.NoUninstall = true`: the plugin can be disabled but not uninstalled, protecting third-party identity bindings.

## 3. Standalone run and deploy

```bash
bash ../build/deploy/dev-cli/plugin-run.sh social
```

See [deploy/README.md](../deploy/README.md) for details.

## 4. Development and CI

- Backend tests: `go test ./plugins/social/...` in the assembled staging `server/`;
- CI (`.github/workflows/ci.yml`) calls `dragzer/build`'s pinned `.github/workflows/plugin-ci.yml`.

## 5. Feature reference

Full feature, API and configuration details are in [feature.md](feature.md).
