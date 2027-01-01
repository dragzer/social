# dragzer/social

**English** | [中文](../zh/README.md)

dragz social login plugin (`social`, version 0.1.0).

- Plugin ID: `social`
- Name: Social Login
- Description: OAuth2/OIDC login for admin users and members, with vendor selection at enable time
- Depends on: `system` (host engine builtin)
- Host repository: [dragzer/system](https://github.com/dragzer/system)

## Preview

| Social Config | Create Social Config |
| --- | --- |
| ![Social Config](../../images/en/01-social-config.png) | ![Create Social Config](../../images/en/02-social-provider-form.png) |

| Social Bindings | Social Login |
| --- | --- |
| ![Social Bindings](../../images/en/03-social-bindings.png) | ![Social Login](../../images/en/04-social-login.png) |

## Layout

```
manifest.json                 plugin metadata
server/                       Go plugin source, migrations and tests
admin/                        admin frontend assets (no page components yet; the host provides the social config, login and binding pages)
admin/locales/                zh/en locale fragments
admin/page-map.json           admin route mapping (empty array)
docs/{zh,en}/docs/            feature and installation guide
images/en/ images/cn/         zh/en documentation screenshots (admin shots flat, same convention as system)
.github/workflows/ci.yml      reusable plugin CI
```

## Install into the host

```bash
dzb validate -dir . -system /path/to/system
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
```

Then rebuild and restart the host, install `social` in "Platform → Plugins", and select the vendors when enabling it.

## Standalone run and deployment

The plugin is compiled into the host binary, so "running the plugin alone" means the minimal stack of host + this plugin. From the repository-family workspace (`system/`, `build/` and this plugin checkout side by side), start it through the `build` repository's `dev` CLI (zero-copy devgen, no prior `dzb assemble`):

```bash
cd ../build
go build -o bin/dev ./cmd/dev          # requires air on PATH: go install github.com/air-verse/air@v1.61.7
./bin/dev up --plugin social all        # first run: postgres/redis + migrations + rendered config + all services
./bin/dev up --plugin social            # daily: services only (air / Vite hot reload)
```

(On Windows the binary is `bin/dev.exe`.) Without `--plugin` every discovered plugin in the workspace is loaded (`system` is always included); `--plugin` only narrows this run and is not persisted. After startup, log in as the platform super admin and enable the plugin under Platform Admin → Plugin Management; logs live in `build/.dev/logs/` (`./bin/dev logs -f`, `./bin/dev status`). Production deployment: [deploy/README.md](deploy/README.md).

## License

MIT, see [LICENSE](../../LICENSE).
