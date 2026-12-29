-- Apple, GitHub, GitLab, Google and WeChat serve both account surfaces.
--
-- Rows created before the dual-surface model carry user_type = 'admin'
-- (001_init.sql stamped every non-member provider admin). Move them to 'both'
-- so the stored row matches the compiled spec (oauth.UserTypeBoth) and the
-- update guard (user_type immutable) keeps accepting edits. Bindings in
-- sys_social_user are untouched: they keep the concrete surface they were
-- created on. Idempotent; the migration engine wraps the file in a transaction.

UPDATE sys_social_provider
SET user_type = 'both'
WHERE provider_type IN ('apple', 'github', 'gitlab', 'google', 'wechat')
  AND user_type <> 'both';
