-- 0024: indexes for queries that otherwise read the whole run and comment history, which only grows.
-- activity is append-only; a new index doesn't touch its guard triggers.
-- The every-minute purge of old progress events (entity_type 'run', action 'run.progress', by at).
-- action leads although it is constant here: without ANALYZE statistics SQLite prefers
-- activity_entity's entity_type = ? to a range on at alone.
CREATE INDEX activity_progress ON activity(action, at) WHERE action = 'run.progress';
-- The every-minute close of runs that stopped sending heartbeats.
CREATE INDEX runs_running ON runs(heartbeat_at) WHERE status = 'running';
-- A gig's history: its comment and run entries, found by the gig id in data. The expression must stay
-- the one in GigHistoryWhere (gigs.go) for the planner to use it.
CREATE INDEX activity_gig ON activity(CAST(json_extract(data, '$.gig_id') AS BIGINT)) WHERE entity_type IN ('comment', 'run');
