BEGIN;

DROP TRIGGER core_grade_score ON answer_grades;
DROP TRIGGER core_answer_score ON submission_answers;
DROP TRIGGER core_submission_score ON submissions;
DROP FUNCTION core_refresh_submission_score();
ALTER TABLE submissions DROP COLUMN grading_status, DROP COLUMN primary_score;

COMMIT;
