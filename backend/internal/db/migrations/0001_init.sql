-- Core schema for the BNB Innovate task manager.

CREATE TABLE users (
    id               BIGSERIAL PRIMARY KEY,
    name             TEXT        NOT NULL,
    email            TEXT        NOT NULL,
    password_hash    TEXT        NOT NULL,
    is_developer     BOOLEAN     NOT NULL DEFAULT false,
    lang             TEXT        NOT NULL DEFAULT 'ro' CHECK (lang IN ('ro', 'ru', 'en')),
    telegram_chat_id BIGINT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

CREATE TABLE sessions (
    token_hash BYTEA PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE clients (
    id               BIGSERIAL PRIMARY KEY,
    name             TEXT        NOT NULL,
    company          TEXT        NOT NULL DEFAULT '',
    country          TEXT        NOT NULL DEFAULT '',
    email            TEXT        NOT NULL DEFAULT '',
    phone            TEXT        NOT NULL DEFAULT '',
    notes            TEXT        NOT NULL DEFAULT '',
    telegram_allowed BOOLEAN     NOT NULL DEFAULT false,
    telegram_chat_id BIGINT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE projects (
    id          BIGSERIAL PRIMARY KEY,
    client_id   BIGINT      REFERENCES clients (id) ON DELETE SET NULL,
    name        TEXT        NOT NULL,
    kind        TEXT        NOT NULL DEFAULT 'site' CHECK (kind IN ('site', 'app', 'other')),
    country     TEXT        NOT NULL DEFAULT '',
    description TEXT        NOT NULL DEFAULT '',
    deadline    DATE,
    price_cents BIGINT      NOT NULL DEFAULT 0 CHECK (price_cents >= 0),
    currency    TEXT        NOT NULL DEFAULT 'EUR',
    payment_due DATE,
    stage       TEXT        NOT NULL DEFAULT 'tz'
        CHECK (stage IN ('tz', 'production', 'deploy', 'testing', 'handover')),
    status      TEXT        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'paused', 'done')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX projects_client_idx ON projects (client_id);

CREATE TABLE payments (
    id           BIGSERIAL PRIMARY KEY,
    project_id   BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    kind         TEXT        NOT NULL DEFAULT 'payment' CHECK (kind IN ('advance', 'payment')),
    amount_cents BIGINT      NOT NULL CHECK (amount_cents > 0),
    paid_on      DATE        NOT NULL,
    note         TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX payments_project_idx ON payments (project_id);

-- A share link gives a client access to one project. "propose" clients can
-- also propose tasks; "view" clients can only follow progress and ask questions.
CREATE TABLE share_links (
    id         BIGSERIAL PRIMARY KEY,
    project_id BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    client_id  BIGINT      REFERENCES clients (id) ON DELETE SET NULL,
    token      TEXT        NOT NULL UNIQUE,
    access     TEXT        NOT NULL CHECK (access IN ('propose', 'view')),
    label      TEXT        NOT NULL DEFAULT '',
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX share_links_project_idx ON share_links (project_id);

CREATE TABLE tasks (
    id                BIGSERIAL PRIMARY KEY,
    project_id        BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    title             TEXT        NOT NULL,
    description       TEXT        NOT NULL DEFAULT '',
    stage             TEXT        NOT NULL DEFAULT 'production'
        CHECK (stage IN ('tz', 'production', 'deploy', 'testing', 'handover')),
    status            TEXT        NOT NULL DEFAULT 'todo'
        CHECK (status IN ('proposed', 'todo', 'in_progress', 'done', 'rejected')),
    estimate_minutes  INTEGER     NOT NULL DEFAULT 0 CHECK (estimate_minutes >= 0),
    deadline          DATE,
    planned_date      DATE,
    assignee_id       BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    sort_order        INTEGER     NOT NULL DEFAULT 0,
    done_at           TIMESTAMPTZ,
    created_by        BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    proposed_by_share BIGINT      REFERENCES share_links (id) ON DELETE SET NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX tasks_project_idx ON tasks (project_id);
CREATE INDEX tasks_planned_idx ON tasks (planned_date);
CREATE INDEX tasks_status_idx ON tasks (status);

-- Comments on tasks and questions from clients on projects.
CREATE TABLE messages (
    id              BIGSERIAL PRIMARY KEY,
    project_id      BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    task_id         BIGINT      REFERENCES tasks (id) ON DELETE CASCADE,
    author_user_id  BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    author_share_id BIGINT      REFERENCES share_links (id) ON DELETE SET NULL,
    body            TEXT        NOT NULL,
    is_question     BOOLEAN     NOT NULL DEFAULT false,
    resolved        BOOLEAN     NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX messages_project_idx ON messages (project_id);
CREATE INDEX messages_task_idx ON messages (task_id);

-- Files are kept in the database so the server stays stateless
-- (it can run on Cloud Run or any container host without a disk).
CREATE TABLE files (
    id          BIGSERIAL PRIMARY KEY,
    project_id  BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    task_id     BIGINT      REFERENCES tasks (id) ON DELETE CASCADE,
    kind        TEXT        NOT NULL CHECK (kind IN ('contract', 'tz', 'attachment')),
    name        TEXT        NOT NULL,
    mime        TEXT        NOT NULL,
    size_bytes  BIGINT      NOT NULL,
    data        BYTEA       NOT NULL,
    uploaded_by BIGINT      REFERENCES users (id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX files_project_idx ON files (project_id);

CREATE TABLE telegram_link_codes (
    code       TEXT PRIMARY KEY,
    user_id    BIGINT REFERENCES users (id) ON DELETE CASCADE,
    client_id  BIGINT REFERENCES clients (id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    CHECK ((user_id IS NULL) <> (client_id IS NULL))
);

-- Remembers which periodic notifications were already sent, so a restart
-- never sends the same reminder twice.
CREATE TABLE notification_log (
    key     TEXT PRIMARY KEY,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
