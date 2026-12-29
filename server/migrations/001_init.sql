-- Social plugin schema and legacy ownership adoption.
--
-- sys_social_provider is a core table, but the plugin_id column, its index and
-- the one-row-per-provider guard belong to this plugin: they are added here on
-- install so the core baseline stays free of social-specific schema. Every
-- statement is idempotent for both fresh installs and upgrades from an older
-- baseline. Meta.DropTables stays empty so uninstall never drops core data.
--
-- Meta.NoUninstall = true: the plugin can be disabled but not uninstalled.

-- ---------------------------------------------------------------------------
-- Core table extension: ownership column, index and uniqueness guard.
-- ---------------------------------------------------------------------------
ALTER TABLE sys_social_provider
  ADD COLUMN IF NOT EXISTS plugin_id VARCHAR(32) NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_social_provider_plugin_id ON sys_social_provider (plugin_id);

-- One row per provider type overall, including disabled rows: a social login
-- capability is configured once, not once per state.
CREATE UNIQUE INDEX IF NOT EXISTS uk_social_provider_one_row
  ON sys_social_provider (provider_type) WHERE deleted_at IS NULL;

-- All provider types are owned by the dragzer/social plugin; user_type is
-- corrected from the provider type so a member-only provider can never be
-- stored for sys_user.
UPDATE sys_social_provider
SET plugin_id = 'social',
    user_type = CASE
      WHEN provider_type IN ('wechat_mini', 'wechat_mp', 'douyin') THEN 'member'
      ELSE 'admin'
    END
WHERE plugin_id <> 'social'
   OR user_type <> CASE
        WHEN provider_type IN ('wechat_mini', 'wechat_mp', 'douyin') THEN 'member'
        ELSE 'admin'
      END;

-- ---------------------------------------------------------------------------
-- Seeds: install-time provider choices (fail closed when nothing is selected).
-- ---------------------------------------------------------------------------
INSERT INTO sys_config
  (config_group, config_key, name, value_type, config_value, default_value, remark)
SELECT
  'basic', 'social.enabledProviders', 'config.label.social_enabledProviders', 'json',
  '[]', '[]', 'config.desc.social_enabledProviders'
WHERE NOT EXISTS (
  SELECT 1 FROM sys_config WHERE config_key = 'social.enabledProviders'
);
