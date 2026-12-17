-- Projects can be paid once (fixed price) or every month (subscription / support).
ALTER TABLE projects
    ADD COLUMN billing       TEXT    NOT NULL DEFAULT 'fixed' CHECK (billing IN ('fixed', 'monthly')),
    ADD COLUMN monthly_cents BIGINT  NOT NULL DEFAULT 0 CHECK (monthly_cents >= 0),
    ADD COLUMN billing_start DATE,
    ADD COLUMN billing_day   INTEGER NOT NULL DEFAULT 1 CHECK (billing_day BETWEEN 1 AND 28);
