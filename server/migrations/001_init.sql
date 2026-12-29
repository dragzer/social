-- Install-time provider choices for the social plugin. The plugin center
-- installs the social plugin with a JSON array of provider types; the catalog,
-- config validation and login handlers read this key back so unselected
-- vendors are completely invisible. Empty by default (fail closed).
INSERT INTO sys_config
  (config_group, config_key, name, value_type, config_value, default_value, remark)
SELECT
  'basic', 'social.enabledProviders', 'config.label.social_enabledProviders', 'json',
  '[]', '[]', 'config.desc.social_enabledProviders'
WHERE NOT EXISTS (
  SELECT 1 FROM sys_config WHERE config_key = 'social.enabledProviders'
);
