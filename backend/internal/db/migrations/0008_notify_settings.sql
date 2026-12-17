-- Each admin chooses which kinds of activity reach them on Telegram, and
-- whether to be told about their own actions too.
ALTER TABLE users
    ADD COLUMN notify_categories TEXT[] NOT NULL
        DEFAULT '{tasks,planning,projects,money,clients,files,reminders}',
    ADD COLUMN notify_own BOOLEAN NOT NULL DEFAULT true;
