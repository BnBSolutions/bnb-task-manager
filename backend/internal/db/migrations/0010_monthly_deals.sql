-- A partner deal can repeat every month ("Alina pays us 100 USD a month")
-- and does not need a project: a deal without one carries its own currency.
ALTER TABLE project_partners
    ALTER COLUMN project_id DROP NOT NULL,
    DROP CONSTRAINT project_partners_project_id_partner_id_key,
    ADD COLUMN currency    TEXT,
    ADD COLUMN recurrence  TEXT NOT NULL DEFAULT 'once' CHECK (recurrence IN ('once', 'monthly')),
    ADD COLUMN start_month DATE,
    ADD COLUMN end_month   DATE,
    ADD CHECK (project_id IS NOT NULL OR currency IS NOT NULL),
    ADD CHECK (recurrence = 'once' OR (mode <> 'percent' AND start_month IS NOT NULL)),
    ADD CHECK (end_month IS NULL OR end_month >= start_month);
-- One one-time deal per partner and project, as before.
CREATE UNIQUE INDEX project_partners_once_key ON project_partners (project_id, partner_id)
    WHERE recurrence = 'once' AND project_id IS NOT NULL;

-- A payment on a monthly deal can name the month it pays (first day of month).
ALTER TABLE partner_payments ADD COLUMN period DATE;
CREATE UNIQUE INDEX partner_payments_period_key ON partner_payments (deal_id, period) WHERE period IS NOT NULL;
