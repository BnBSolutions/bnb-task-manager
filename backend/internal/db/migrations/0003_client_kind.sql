-- The other side of a project can be a client or a partner.
ALTER TABLE clients ADD COLUMN kind TEXT NOT NULL DEFAULT 'client' CHECK (kind IN ('client', 'partner'));
