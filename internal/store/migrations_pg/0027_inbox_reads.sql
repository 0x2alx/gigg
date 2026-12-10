-- 0027 (PostgreSQL twin): see migrations/0027_inbox_reads.sql.
CREATE TABLE inbox_reads (
  gig_id  BIGINT NOT NULL REFERENCES gigs (id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  read_at BIGINT NOT NULL,
  PRIMARY KEY (gig_id, user_id)
);
CREATE INDEX inbox_reads_user ON inbox_reads (user_id);
