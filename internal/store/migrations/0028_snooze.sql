-- 0028: snooze, per user and gig: the gig leaves that user's own board and table views until `until`
-- (NULL: until something changes). A comment, a status change, or a run starting or ending deletes the
-- gig's rows (it wakes for everyone who snoozed it). Nothing else reads it: claims, notifications and
-- the API's lists (unless asked) are unchanged.
CREATE TABLE gig_snoozes (
  gig_id     INTEGER NOT NULL REFERENCES gigs(id) ON DELETE CASCADE,
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  until      INTEGER,
  snoozed_at INTEGER NOT NULL,
  PRIMARY KEY (gig_id, user_id)
) STRICT;
CREATE INDEX gig_snoozes_user ON gig_snoozes(user_id);
