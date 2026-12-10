-- 0028 (PostgreSQL twin): see migrations/0028_snooze.sql.
CREATE TABLE gig_snoozes (
  gig_id     BIGINT NOT NULL REFERENCES gigs (id) ON DELETE CASCADE,
  user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  until      BIGINT,
  snoozed_at BIGINT NOT NULL,
  PRIMARY KEY (gig_id, user_id)
);
CREATE INDEX gig_snoozes_user ON gig_snoozes (user_id);
