BEGIN;

DROP VIEW audit_test_summary;
DROP TABLE idempotency_keys;
DROP TABLE answer_grades;
DROP TABLE submission_answers;
DROP TABLE proctoring_events;
DROP TABLE submissions;
DROP TABLE test_sessions;
ALTER TABLE tests DROP CONSTRAINT tests_current_version_fk;
DROP TABLE test_versions;
DROP TABLE tests;
DROP TABLE class_memberships;
DROP TABLE classes;
DROP TABLE auth_sessions;
DROP TABLE users;

COMMIT;
