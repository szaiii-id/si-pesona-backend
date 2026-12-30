DROP TABLE IF EXISTS refresh_tokens;

ALTER TABLE users DROP CONSTRAINT IF EXISTS check_token_version;
ALTER TABLE users DROP COLUMN IF EXISTS token_version;
