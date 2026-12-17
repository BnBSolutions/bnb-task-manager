-- A payment can be tied to one month of one monthly charge ("April API fee").
ALTER TABLE payments
    ADD COLUMN charge_id BIGINT REFERENCES monthly_charges (id) ON DELETE SET NULL,
    ADD COLUMN period    DATE,
    ADD CHECK ((charge_id IS NULL) = (period IS NULL));
CREATE UNIQUE INDEX payments_charge_period_key ON payments (charge_id, period) WHERE charge_id IS NOT NULL;
