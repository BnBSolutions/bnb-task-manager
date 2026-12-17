-- A project can be several things at once, e.g. a website and an app.
ALTER TABLE projects ADD COLUMN kinds TEXT[] NOT NULL DEFAULT ARRAY['site']
    CHECK (cardinality(kinds) > 0 AND kinds <@ ARRAY['site', 'app', 'other']);
UPDATE projects SET kinds = ARRAY[kind];
ALTER TABLE projects DROP COLUMN kind;
