BEGIN;

CREATE TABLE core_event_outbox (
    event_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    topic text NOT NULL CHECK (topic IN ('proctoring-events', 'test-submissions')),
    source_key text NOT NULL,
    partition_key uuid NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    published_at timestamptz,
    UNIQUE (topic, source_key)
);

CREATE INDEX core_event_outbox_pending_idx
    ON core_event_outbox (topic, created_at, event_id) WHERE published_at IS NULL;

-- Deferred to commit so the event includes answers and grades written by CORE-03.
CREATE FUNCTION core_enqueue_submission_result() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    target uuid;
    event uuid := gen_random_uuid();
BEGIN
    IF TG_TABLE_NAME = 'submissions' THEN
        target := NEW.id;
    ELSE
        target := NEW.submission_id;
    END IF;

    -- Serialize concurrent grade updates for the same submission before taking a score snapshot.
    PERFORM 1 FROM submissions WHERE id = target FOR NO KEY UPDATE;

    INSERT INTO core_event_outbox (event_id, topic, source_key, partition_key, payload)
    SELECT event, 'test-submissions', sub.id::text || ':' || txid_current()::text, sub.session_id,
        jsonb_build_object(
            'eventId', event, 'submissionId', sub.id, 'sessionId', sub.session_id,
            'testId', sess.test_id, 'versionId', sess.test_version_id, 'studentId', sess.student_id,
            'mode', sess.mode, 'submittedAt', sub.submitted_at,
            'score',
                COALESCE((SELECT sum(a.auto_score) FROM submission_answers a WHERE a.submission_id = sub.id), 0)
                + COALESCE((SELECT sum(g.score) FROM answer_grades g WHERE g.submission_id = sub.id), 0),
            'recordedAt', clock_timestamp()
        )
    FROM submissions sub JOIN test_sessions sess ON sess.id = sub.session_id
    WHERE sub.id = target
    ON CONFLICT (topic, source_key) DO NOTHING;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER core_submission_result
AFTER INSERT ON submissions DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION core_enqueue_submission_result();

CREATE CONSTRAINT TRIGGER core_graded_result
AFTER INSERT OR UPDATE ON answer_grades DEFERRABLE INITIALLY DEFERRED
FOR EACH ROW EXECUTE FUNCTION core_enqueue_submission_result();

COMMIT;
