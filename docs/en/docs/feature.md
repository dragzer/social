# Social login and binding

> Excerpted from the `dragzer/system` documentation site; site-relative links (such as `/features/social-login`) resolve against the host docs at <https://github.com/dragzer/system/tree/main/docs/en>.
>
> Provider declarations and enable-time vendor selection live in the `dragzer/social` plugin; OAuth2/OIDC state encryption, CSRF checks, binding and session issuance remain in the `dragzer/system` host.

Social login allows users to use third-party platform identities to log in to the management backend and bind external identities to existing accounts. The security design includes OAuth2 PKCE, `nonce`, `state` dual-channel verification (encrypted cookie + Redis backup) and one-time login exchange code.

![OAuth flow](/diagrams-en/oauth-flow.svg)

## 1. Isolation of vendor type and account type

### 1.1 11 Providers declared by the plugin (three account-type tiers)

The `social` plugin declares 11 `provider_type` values through `plugin.AuthProviderContributor`. Each type's `UserType` is a fixed single value: `admin` (management backend only), `member` (member side only) or `both` (dual surface):

- **Dual surface `both`** (usable by both the management backend and the member side): `apple`, `github`, `gitlab`, `google`, `wechat` (WeChat open platform website application)
- **Management backend only `admin`**: `dingtalk` (DingTalk), `feishu` (Feishu), `wecom` (Enterprise WeChat)
- **Member side only `member`**: `wechat_mini` (WeChat mini program), `wechat_mp` (WeChat official account), `douyin` (Douyin)

`apple` uses Apple Sign In (OIDC with `response_mode=form_post`, so its callback also accepts POST); `github`, `google` and `gitlab` are standard OAuth2 / OIDC; `wechat`, `dingtalk`, `feishu` and `wecom` use vendor default endpoints.

### 1.2 Account type `user_type`

`sys_social_provider.user_type` is `admin`, `member` or `both`; `sys_social_user` still records only the concrete surface a binding was created on (`admin` or `member`).

- **Dual-surface vendors**: a single `sys_social_provider` row (`user_type='both'`) serves both the management backend and the member side with the same client_id/secret; each surface writes its own `sys_social_user` binding row, and the `sys_social_user_check_provider_type` trigger accepts `p.user_type = NEW.user_type OR p.user_type = 'both'`.
- **Management backend**: available providers are `user_type IN ('admin','both')`; member-only types never appear on the admin login or binding pages.
- **Member side**: available providers are `user_type IN ('member','both')`; `member_source_channel` likewise accepts bindings whose provider is `p.user_type IN ('member','both')`.
- **Upgrade**: existing rows of dual-surface vendors are moved from `admin` to `both` by `social/server/migrations/002_dual_surface_providers.sql`; the core migration `002_social_provider_dual_surface.sql` widens `sys_social_provider_user_type_check` and recreates that trigger.

:::warning Member-side OAuth login has not yet opened routing
The `Routes()` of `dragzer/member` `server/plugin.go` only contains member CRUD, level CRUD and platform member account CRUD, and has no C-side member OAuth login interface (code comments mark the adapter and login endpoint as planned for a later stage). Dual-surface vendors currently take effect only in the data model, the configuration catalog and member binding reads — do not assume members can already call `/api/member/auth/...` to sign in.
:::

### 1.3 Enable constraints for each type of list

Database partial unique index `uk_social_provider_one_enabled`:

```sql
CREATE UNIQUE INDEX uk_social_provider_one_enabled
ON public.sys_social_provider (user_type, provider_type)
WHERE (enabled AND (deleted_at IS NULL));
```

Meaning: Only one configuration record of the same manufacturer can be enabled under the same `user_type`; multiple unenabled draft configurations can be saved for backup. If you hit this constraint when creating/modifying or enabling a configuration, the backend will return a conflict error, indicating that there is already an enabled item of the same type (consistent with the `uk_social_provider_one_enabled` index in `migrations/001_init.sql`). A dual-surface vendor (`user_type='both'`) also keeps a single configuration row (`uk_social_provider_one_row` is unique on `provider_type` globally), never one row per surface.

## 2. Configuration Management (Social Configuration Tab)

- **Page entrance**: Platform management → Configuration management → Social configuration (`/platform/config?tab=social`, component `/system/config/index`)
- **Entry follows plugin state**: while the `social` plugin is disabled the Social configuration tab is hidden entirely, opening `?tab=social` directly falls back to Website configuration, and `/api/system/auth-providers/catalog` is filtered to providers declared by enabled plugins
- **Button mount menu**: `system_config_oauth` (hide submenu node)
- **Permission Prefix**: `system:config:auth-provider*`, all require `Platform: true`
- **Account surface selection**: the create form picks a vendor first, then offers Platform user / Platform member as multi-select cards covering every surface the vendor supports (all checked by default). The submitted `user_type` collapses to `admin` / `member` / `both` and is persisted by the backend after validating it against the vendor's declared capabilities (locked on edit). A dual-surface vendor may be narrowed to one surface or kept on both, with a single row per vendor.

| Operation | method | path | Permission code | Description |
| --- | --- | --- | --- | --- |
| Configuration list | GET | `/api/system/auth-providers` | `system:config:auth-provider` |  |
| New configuration | POST | `/api/system/auth-providers` | `system:config:auth-provider:create` |  |
| Modify configuration | PUT | `/api/system/auth-providers/:id` | `system:config:auth-provider:update` | Sensitive fields such as Client Secret are stored encrypted |
| Start and stop configuration | PUT | `/api/system/auth-providers/:id/enabled` | `system:config:auth-provider:status` | Subject to single enabled unique index |
| Delete configuration | DELETE | `/api/system/auth-providers/:id` | `system:config:auth-provider:delete` |  |
| Connectivity test | POST | `/api/system/auth-providers/:id/test` | `system:config:auth-provider:update` (reuse modification permissions, no new button) | Check discovery endpoint, reachability, credential shape, audit action `execute` |

The login page reads the list of publicly available vendors: `GET /api/auth/providers` (Public), and the login page component `LoginFormPanel` renders the enabled social login portal (`SocialProviderIcon`) in the form of a pure icon button.

## 3. Detailed explanation of login process (PKCE + exchange code)

OAuth login is divided into three stages: "Callback → Redirect result code → Front-end exchange code for Token" to avoid exposing JWT directly in browser URL query parameters:

1. **Initiated**: The browser accesses the public interface `GET /api/auth/oauth/:id/start` (speed limit 10/minute).
   - The server generates PKCE `code_verifier` and `S256` challenge, `state` (UUID) and `nonce`.
   - Encrypt the PKCE verifier, nonce, and state and store them in the **HttpOnly Cookie**, and write the **Redis backup key** (TTL `600` seconds) - double writing is for compatibility with the scenario where cookies are lost due to the SameSite Cookie policy of some browsers during the Apple `form_post` cross-site POST callback.
   - 302 redirect to the manufacturer authorization page.
2. **Callback**: `GET` or `POST /api/auth/oauth/:id/callback` (Public, rate limit 10/minute).
   - Verify `state`, PKCE verifier and `nonce`, use `crypto/subtle.ConstantTimeCompare` for constant time comparison to prevent timing side channels.
   - Use code to exchange for manufacturer token and obtain user information. Press `(user_type, provider_type, external_user_id / openid / unionid)` to find `sys_social_user` binding.
   - **Bound and the local account is normal**: Generate a one-time random exchange code `exchangeCode`, store `oauthExchangeResponse` into the Redis key `oauth:exchange:<code>` (short TTL, **Destroy once retrieved**), 302 jumps back to the front-end page `/auth/oauth-callback?code=...`.
   - **The external identity is not bound to the local account**: Return the one-time "bind token" (bind token) and jump to `/auth/oauth-callback`. The frontend guides the user to enter the existing account password to complete the binding; if the bound identity has been occupied, the provider has been bound, etc., record the failure reason key (such as `oauth_audit.reason.identity_taken`, `provider_bound`, `binding_required`, `not_bound`, `account_disabled`).
3. **Exchange token**: The frontend calls `POST /api/auth/oauth/exchange` (Public, speed limit 10/minute, audit module `auth.session` / action `login`) to submit the exchange code.
   - The response directly contains the standard login token fields (Access Token, expiration time, etc.), and an additional `identity` object: `providerType`, `externalUsername`, `externalEmail`, `externalUserId`, `username`, `nickname`.
4. **Result confirmation page**: `/auth/oauth-callback` (static routing, no login required) uses the `OAuthExchangeCard` component to display three equal status cards (processing/success/failure). The success status uses three lines of `dl.auth-oauth-result-details` to display "social account, local account, jump destination". Then use the Refresh Token written in the HttpOnly Cookie to enter the background normally or jump back to the source page (for example, the binding initiated by the personal center `/profile` will jump back to `/profile`).

## 4. Binding and unbinding

### 4.1 Bind external identity with existing account and password

- Interface: `POST /api/auth/oauth/bind` (**Public**, speed limit 10/minute, audit `auth.session` / `login`).
- The request carries the one-time bind token returned by the callback + the local account username and password; after the verification is passed, the `sys_social_user` binding is established and the complete login session is returned directly.

### 4.2 View/unbind your own social accounts in the personal center

- Data table: `sys_social_user` (stores `user_id`, `provider_type`, `user_type`, external user IDs, external nicknames, etc.).
- In the "Social Binding" section of the personal center `/profile` (component `/profile/index` → `ProfilePage`):

| Operation | method | path | Permission requirements |
| --- | --- | --- | --- |
| List my bound identities | GET | `/api/auth/identities` | Just log in |
| List all configured social vendors (including disabled items) | GET | `/api/auth/social-providers` | Just log in (the frontend of the disabled item shows that it cannot be bound/displayed only) |
| Unbind the specified identity | DELETE | `/api/auth/identities/:id` | Just log in, audit module `auth.profile`, action `unbind_oauth` |

### 4.3 Administrators unbind other people’s social accounts

- The platform super administrator unbinds the social identity of the specified account in "User Management": `DELETE /api/system/users/:id/social-bindings/:bindingId` (`Platform: true`, permission code `system:user:social-unbind`, audit action `unbind_oauth`).
- Note: The earlier versions of `GET /api/system/social-users` and `DELETE /api/system/social-users/:id` **have been deleted and merged into user management** (see `routes.golden` change notes), do not call them according to the old documents.

## 5. Data Sheet and Audit

| table | function |
| --- | --- |
| `sys_social_provider` | Social login vendor configuration (`user_type`, `provider_type`, client_id, encryption secret, callback address, `enabled`) |
| `sys_social_user` | Binding relationship between external identity and local account/member account |
| `sys_social_bind_log` | Social binding/unbinding operation log (bind, unbind results and reasons) |

**Bind log vs login log division of responsibilities** (from `routes.golden` comment):

- **Login Log** (`/api/system/logs/login`): Record all login actions - password login success/failure, OAuth login success/failure are recorded here.
- **Binding Log** (`/api/system/logs/oauth`): Only records the binding and unbinding behavior of `bind` / `unbind`, permission code `system:oauth-audit:query` (button name "Query Binding Log").

:::caution Known issue: The menu line on the binding log page is missing
`GET /api/system/logs/oauth` declares `MenuCode: "system_oauth_audit"`, and the front-end `page-map.tsx` also registers `/system/log/oauth` corresponding to `OAuthAuditPage`, but neither `001_init.sql` nor `plugin.sql` inserts the page menu line of `code = 'system_oauth_audit'`. If the permission button of the core plugin cannot find the parent menu, it will trigger the startup failure protection of `plugincenter` (reported as `permission "system:oauth-audit:query" ... has no owning menu`). For the manual repair menu SQL, see [Startup and database issues](/faq/startup).
:::
