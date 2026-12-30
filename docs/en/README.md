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
docs/{zh,en}/deploy/          standalone run and deploy guide
images/en/ images/cn/         zh/en documentation screenshots (admin shots flat, same convention as system)
../build/deploy/dev-cli/plugin-run.sh   standalone run script
.github/workflows/ci.yml      reusable plugin CI
```

## Install into the host

```bash
dzb validate -dir . -system /path/to/system
dzb assemble -workspace /tmp/staging -system /path/to/system -dir . -force
```

Then rebuild and restart the host, install `social` in "Platform → Plugins", and select the vendors when enabling it.

## Standalone run

```bash
bash ../build/deploy/dev-cli/plugin-run.sh social
```

See [docs/README.md](docs/README.md), [deploy/README.md](deploy/README.md) and [feature.md](docs/feature.md).

## License

MIT, see [LICENSE](../../LICENSE).
