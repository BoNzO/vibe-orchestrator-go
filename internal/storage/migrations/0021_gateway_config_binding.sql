-- Bind each gateway authorization to the recorded configuration fingerprint at
-- authorization time. The real profile refuses to reserve when the authorization
-- was issued for a different (or missing) configuration.
ALTER TABLE gateway_authorizations ADD COLUMN config_fingerprint TEXT NOT NULL DEFAULT '';
