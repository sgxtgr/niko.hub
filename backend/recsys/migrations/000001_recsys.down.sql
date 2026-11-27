BEGIN;
DROP VIEW recsys.candidates;
DROP VIEW recsys.answer_observations;
DROP TABLE recsys.submission_state;
DROP TABLE recsys.processed_events;
DROP SCHEMA recsys;
COMMIT;
