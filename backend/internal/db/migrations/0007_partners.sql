-- Partners come in two types: product partners (we build and sell our own
-- products together and split the revenue) and referral partners (they bring
-- us clients). A client remembers which partner brought it.
ALTER TABLE clients
    ADD COLUMN partner_type TEXT CHECK (partner_type IN ('product', 'referral')),
    ADD COLUMN referred_by  BIGINT REFERENCES clients (id) ON DELETE SET NULL,
    ADD CHECK (partner_type IS NULL OR kind = 'partner'),
    ADD CHECK (referred_by IS NULL OR referred_by <> id);
UPDATE clients SET partner_type = 'referral' WHERE kind = 'partner';

-- A project can be one of our own products rather than work for a client.
ALTER TABLE projects ADD COLUMN own_product BOOLEAN NOT NULL DEFAULT false;

-- What a project owes a partner or a partner owes us: a fixed amount to
-- receive from them, a fixed amount we owe them, or their percentage of what
-- the project earns.
CREATE TABLE project_partners (
    id           BIGSERIAL PRIMARY KEY,
    project_id   BIGINT       NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    partner_id   BIGINT       NOT NULL REFERENCES clients (id) ON DELETE CASCADE,
    mode         TEXT         NOT NULL CHECK (mode IN ('receive', 'owe', 'percent')),
    amount_cents BIGINT       NOT NULL DEFAULT 0 CHECK (amount_cents >= 0),
    percent      NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (percent >= 0 AND percent <= 100),
    note         TEXT         NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CHECK ((mode = 'percent' AND percent > 0) OR (mode <> 'percent' AND amount_cents > 0)),
    UNIQUE (project_id, partner_id)
);
CREATE INDEX project_partners_partner_idx ON project_partners (partner_id);

-- Money settled on one deal: received from the partner for 'receive', paid
-- to the partner for 'owe' and 'percent'.
CREATE TABLE partner_payments (
    id           BIGSERIAL PRIMARY KEY,
    deal_id      BIGINT      NOT NULL REFERENCES project_partners (id) ON DELETE CASCADE,
    amount_cents BIGINT      NOT NULL CHECK (amount_cents > 0),
    paid_on      DATE        NOT NULL,
    note         TEXT        NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX partner_payments_deal_idx ON partner_payments (deal_id);
