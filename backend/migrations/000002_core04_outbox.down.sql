BEGIN;
DROP TRIGGER core_graded_result ON answer_grades;
DROP TRIGGER core_submission_result ON submissions;
DROP FUNCTION core_enqueue_submission_result();
DROP TABLE core_event_outbox;
COMMIT;
