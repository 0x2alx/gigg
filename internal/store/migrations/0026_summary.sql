-- 0026: a gig's summary: a short, current "where it's at" (at most 1500 characters), replaced on each
-- update. summary_at and summary_by say when and by whom it was last set; NULL until then.
ALTER TABLE gigs ADD COLUMN summary_md TEXT NOT NULL DEFAULT '';
ALTER TABLE gigs ADD COLUMN summary_at INTEGER;
ALTER TABLE gigs ADD COLUMN summary_by INTEGER;
