-- Recurring monthly charges on a project (API, hosting, support...), billed
-- on top of the one-time price. A project paid only monthly has price 0.
CREATE TABLE monthly_charges (
    id           BIGSERIAL PRIMARY KEY,
    project_id   BIGINT      NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    name         TEXT        NOT NULL,
    amount_cents BIGINT      NOT NULL CHECK (amount_cents > 0),
    billing_day  INTEGER     NOT NULL DEFAULT 1 CHECK (billing_day BETWEEN 1 AND 28),
    start_date   DATE        NOT NULL,
    end_date     DATE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (end_date IS NULL OR end_date >= start_date)
);
CREATE INDEX monthly_charges_project_idx ON monthly_charges (project_id);
