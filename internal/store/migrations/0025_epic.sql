-- 0025: epic on gigs. A bigger piece of work (often the gig others depend on) that stands out on the
-- board. A property of the gig, set like its other fields; nothing else reads it.
ALTER TABLE gigs ADD COLUMN epic INTEGER NOT NULL DEFAULT 0 CHECK (epic IN (0, 1));
