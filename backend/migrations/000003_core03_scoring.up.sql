BEGIN;

ALTER TABLE submissions
    ADD COLUMN primary_score integer NOT NULL DEFAULT 0 CHECK (primary_score >= 0),
    ADD COLUMN grading_status text NOT NULL DEFAULT 'checked'
        CHECK (grading_status IN ('checked', 'pending_expert_review'));

CREATE FUNCTION core_refresh_submission_score() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    target uuid;
BEGIN
    IF TG_OP = 'DELETE' THEN
        target := OLD.submission_id;
    ELSIF TG_TABLE_NAME = 'submissions' THEN
        target := NEW.id;
    ELSE
        target := NEW.submission_id;
    END IF;
    UPDATE submissions AS sub
    SET primary_score = COALESCE((SELECT sum(auto_score) FROM submission_answers WHERE submission_id = target), 0)
        + COALESCE((SELECT sum(score) FROM answer_grades WHERE submission_id = target), 0),
        grading_status = CASE WHEN EXISTS (
            SELECT 1 FROM submission_answers a
            WHERE a.submission_id = target AND a.answer_type = 'extended'
              AND NOT EXISTS (SELECT 1 FROM answer_grades g WHERE g.submission_id = a.submission_id AND g.question_id = a.question_id)
        ) THEN 'pending_expert_review' ELSE 'checked' END
    WHERE sub.id = target;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER core_submission_score
AFTER INSERT ON submissions DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION core_refresh_submission_score();

CREATE CONSTRAINT TRIGGER core_answer_score
AFTER INSERT OR UPDATE ON submission_answers DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION core_refresh_submission_score();

CREATE CONSTRAINT TRIGGER core_grade_score
AFTER INSERT OR UPDATE OR DELETE ON answer_grades DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION core_refresh_submission_score();

COMMIT;
