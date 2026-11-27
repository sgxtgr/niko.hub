BEGIN;
CREATE SCHEMA recsys;
REVOKE ALL ON SCHEMA recsys FROM PUBLIC;
CREATE TABLE recsys.processed_events (
 event_id uuid PRIMARY KEY,
 submission_id uuid NOT NULL REFERENCES public.submissions(id),
 processed_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE recsys.submission_state (
 submission_id uuid PRIMARY KEY REFERENCES public.submissions(id),
 recorded_at timestamptz NOT NULL
);
-- Live projection: individually verified short answers, including mixed submissions.
CREATE VIEW recsys.answer_observations AS
SELECT s.id AS submission_id, t.student_id, t.test_id, t.test_version_id,
 a.question_id, q.literacy_area, q.topic, a.auto_score AS score,
 q.max_score, s.submitted_at AS answered_at
FROM public.submissions s
JOIN public.test_sessions t ON t.id=s.session_id
JOIN public.submission_answers a ON a.submission_id=s.id
JOIN analytics.question_catalog q ON q.test_version_id=t.test_version_id AND q.question_id=a.question_id
WHERE t.status='submitted' AND a.answer_type='short'
AND a.auto_score BETWEEN 0 AND q.max_score
AND NOT EXISTS (SELECT 1 FROM public.answer_grades g WHERE g.submission_id=s.id AND g.question_id=a.question_id);
CREATE VIEW recsys.candidates AS
SELECT t.id AS test_id, q.test_version_id, q.question_id, q.literacy_area, q.topic
FROM public.tests t JOIN analytics.question_catalog q ON q.test_version_id=t.current_version_id;
REVOKE ALL ON ALL TABLES IN SCHEMA recsys FROM PUBLIC;
COMMIT;
