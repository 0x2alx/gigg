-- 0024 (PostgreSQL twin): see migrations/0024_activity_run_indexes.sql. activity_gig's expression is
-- what json_extract in GigHistoryWhere becomes after the driver's rewrite (pg.go).
CREATE INDEX activity_progress ON activity (action, at) WHERE action = 'run.progress';
CREATE INDEX runs_running ON runs (heartbeat_at) WHERE status = 'running';
CREATE INDEX activity_gig ON activity ((CAST((data::jsonb ->> 'gig_id') AS BIGINT))) WHERE entity_type IN ('comment', 'run');
