-- 0026 (PostgreSQL twin): see migrations/0026_summary.sql.
ALTER TABLE gigs ADD COLUMN summary_md TEXT NOT NULL DEFAULT '';
ALTER TABLE gigs ADD COLUMN summary_at BIGINT;
ALTER TABLE gigs ADD COLUMN summary_by BIGINT;
