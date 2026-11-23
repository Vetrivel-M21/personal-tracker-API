ALTER TABLE todos ADD COLUMN status varchar(20) NOT NULL DEFAULT 'todo';
ALTER TABLE todos ADD COLUMN priority varchar(20) NOT NULL DEFAULT 'medium';
UPDATE todos SET status = 'done' WHERE completed = 1 OR completed = true;
ALTER TABLE todos DROP COLUMN completed;
