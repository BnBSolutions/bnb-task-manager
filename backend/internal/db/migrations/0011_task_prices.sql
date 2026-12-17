-- Extra work billed on top of the project price: a task can carry its own
-- price, owed once the task is done (e.g. a change asked for after handover).
ALTER TABLE tasks ADD COLUMN price_cents BIGINT NOT NULL DEFAULT 0 CHECK (price_cents >= 0);
