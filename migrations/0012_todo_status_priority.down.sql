ALTER TABLE todos ADD COLUMN completed boolean NOT NULL DEFAULT false;
UPDATE todos SET completed = true WHERE status = 'done';
ALTER TABLE todos DROP COLUMN status;
ALTER TABLE todos DROP COLUMN priority;
