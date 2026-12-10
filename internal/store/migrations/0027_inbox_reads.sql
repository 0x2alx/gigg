-- 0027: Inbox read state, per user and gig, for the gig's current wait. A row means the user marked
-- the item read at read_at; a new question or report on the gig, or the gig entering a Waiting status
-- again, deletes the gig's rows, so the item is unread for everyone.
CREATE TABLE inbox_reads (
  gig_id  INTEGER NOT NULL REFERENCES gigs(id) ON DELETE CASCADE,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  read_at INTEGER NOT NULL,
  PRIMARY KEY (gig_id, user_id)
) STRICT;
CREATE INDEX inbox_reads_user ON inbox_reads(user_id);
