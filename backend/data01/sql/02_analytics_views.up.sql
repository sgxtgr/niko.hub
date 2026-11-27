BEGIN;
CREATE VIEW analytics.submission_scores AS
WITH grades AS (
    SELECT submission_id, question_id, sum(score) AS manual_score
    FROM public.answer_grades GROUP BY submission_id, question_id
), expected AS (
    SELECT s.id AS submission_id, count(q.question_id) AS expected_count,
           sum(q.max_score) AS max_score
    FROM public.submissions s
    JOIN public.test_sessions t ON t.id = s.session_id
    LEFT JOIN analytics.question_catalog q ON q.test_version_id = t.test_version_id
    GROUP BY s.id
), actual AS (
    SELECT a.submission_id, count(*) AS answer_count,
           count(*) FILTER (WHERE q.question_id IS NULL) AS unknown_count,
           count(*) FILTER (WHERE a.answer_type = 'extended') AS extended_count,
           count(*) FILTER (WHERE a.auto_score > q.max_score OR g.manual_score > q.max_score
               OR (a.answer_type = 'short' AND g.manual_score IS NOT NULL)) AS invalid_count,
           sum(CASE WHEN a.answer_type = 'short' THEN a.auto_score ELSE g.manual_score END) AS recorded_score
    FROM public.submission_answers a
    JOIN public.submissions s ON s.id = a.submission_id
    JOIN public.test_sessions t ON t.id = s.session_id
    LEFT JOIN analytics.question_catalog q ON q.test_version_id = t.test_version_id AND q.question_id = a.question_id
    LEFT JOIN grades g ON g.submission_id = a.submission_id AND g.question_id = a.question_id
    GROUP BY a.submission_id
), classified AS (
    SELECT s.id AS submission_id, t.student_id, t.test_id, t.test_version_id, t.mode,
           s.submitted_at, e.expected_count, coalesce(a.answer_count, 0) AS answer_count,
           e.max_score, a.recorded_score,
           CASE WHEN t.status <> 'submitted' THEN 'invalid_session'
                WHEN e.expected_count = 0 OR coalesce(a.unknown_count, 0) > 0 THEN 'missing_metadata'
                WHEN coalesce(a.invalid_count, 0) > 0 THEN 'invalid_score'
                WHEN coalesce(a.answer_count, 0) <> e.expected_count THEN 'incomplete_answers'
                WHEN a.extended_count > 0 THEN 'manual_review_unverified'
                ELSE 'complete' END AS score_status
    FROM public.submissions s JOIN public.test_sessions t ON t.id = s.session_id
    JOIN expected e ON e.submission_id = s.id LEFT JOIN actual a ON a.submission_id = s.id
)
SELECT *, CASE WHEN score_status = 'complete' THEN recorded_score END AS final_score,
       CASE WHEN score_status = 'complete' THEN round(100.0 * recorded_score / nullif(max_score, 0), 2) END AS score_percent
FROM classified;
REVOKE ALL ON analytics.submission_scores FROM PUBLIC;
COMMIT;
