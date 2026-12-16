-- A membership covers a chosen period: from valid_from up to (not including) valid_until.
ALTER TABLE user_memberships ADD COLUMN valid_from TIMESTAMPTZ;
UPDATE user_memberships SET valid_from = created_at;
ALTER TABLE user_memberships ALTER COLUMN valid_from SET NOT NULL;
