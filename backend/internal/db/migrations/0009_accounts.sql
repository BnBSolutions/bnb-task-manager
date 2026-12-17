-- Clients and partners get their own login, replacing the passwordless
-- share links. An admin sends an invite link; the person picks a password.
ALTER TABLE clients
    ADD COLUMN access         TEXT        NOT NULL DEFAULT 'propose' CHECK (access IN ('propose', 'view')),
    ADD COLUMN account_active BOOLEAN     NOT NULL DEFAULT false,
    ADD COLUMN password_hash  TEXT,
    ADD COLUMN invite_hash    BYTEA,
    ADD COLUMN invite_expires TIMESTAMPTZ,
    ADD COLUMN last_login     TIMESTAMPTZ,
    ADD CHECK (NOT account_active OR password_hash IS NOT NULL);
CREATE UNIQUE INDEX clients_login_email_key ON clients (lower(email)) WHERE account_active;
CREATE UNIQUE INDEX clients_invite_key ON clients (invite_hash) WHERE invite_hash IS NOT NULL;

CREATE TABLE client_sessions (
    token_hash BYTEA PRIMARY KEY,
    client_id  BIGINT      NOT NULL REFERENCES clients (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX client_sessions_client_idx ON client_sessions (client_id);

ALTER TABLE messages ADD COLUMN author_client_id BIGINT REFERENCES clients (id) ON DELETE SET NULL;
ALTER TABLE tasks ADD COLUMN proposed_by_client BIGINT REFERENCES clients (id) ON DELETE SET NULL;

-- Keep what each client could do through their newest link, then retire the links.
UPDATE clients c SET access = l.access
FROM (SELECT DISTINCT ON (client_id) client_id, access FROM share_links
      WHERE client_id IS NOT NULL AND revoked_at IS NULL ORDER BY client_id, created_at DESC) l
WHERE l.client_id = c.id;
UPDATE share_links SET revoked_at = now() WHERE revoked_at IS NULL;
