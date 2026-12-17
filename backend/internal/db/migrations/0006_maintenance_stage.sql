-- After handover a project can move to maintenance.
ALTER TABLE projects DROP CONSTRAINT projects_stage_check;
ALTER TABLE projects ADD CONSTRAINT projects_stage_check
    CHECK (stage IN ('tz', 'production', 'deploy', 'testing', 'handover', 'maintenance'));
ALTER TABLE tasks DROP CONSTRAINT tasks_stage_check;
ALTER TABLE tasks ADD CONSTRAINT tasks_stage_check
    CHECK (stage IN ('tz', 'production', 'deploy', 'testing', 'handover', 'maintenance'));
