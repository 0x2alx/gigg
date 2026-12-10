-- 0025 (PostgreSQL twin): see migrations/0025_epic.sql.
ALTER TABLE gigs ADD COLUMN epic BIGINT NOT NULL DEFAULT 0 CHECK (epic IN (0, 1));
