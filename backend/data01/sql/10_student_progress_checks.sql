\echo [DATA-01] Stage 2.3 checks
BEGIN;
DO $$
BEGIN
    IF (SELECT count(*) FROM analytics.student_progress) <>
       (SELECT count(*) FROM analytics.submission_scores WHERE score_status = 'complete' AND score_percent IS NOT NULL) THEN
        RAISE EXCEPTION 'Progress row count mismatch';
    END IF;
    IF EXISTS (SELECT submission_id FROM analytics.student_progress GROUP BY submission_id HAVING count(*) <> 1) THEN
        RAISE EXCEPTION 'Duplicate submission';
    END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.student_progress p
        LEFT JOIN analytics.submission_scores s USING (submission_id)
        WHERE s.submission_id IS NULL OR s.score_status <> 'complete'
           OR p.score_percent IS DISTINCT FROM s.score_percent
           OR p.score_percent NOT BETWEEN 0 AND 100
           OR p.delta_percent_points NOT BETWEEN -100 AND 100
    ) THEN RAISE EXCEPTION 'Invalid score'; END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.student_progress p
        LEFT JOIN LATERAL (
            SELECT s.submission_id, s.score_percent
            FROM analytics.submission_scores s
            WHERE s.score_status = 'complete' AND s.score_percent IS NOT NULL
              AND (s.student_id,s.test_id,s.test_version_id,s.mode) = (p.student_id,p.test_id,p.test_version_id,p.mode)
              AND (s.submitted_at,s.submission_id) < (p.submitted_at,p.submission_id)
            ORDER BY s.submitted_at DESC,s.submission_id DESC LIMIT 1
        ) prev ON true
        WHERE p.previous_submission_id IS DISTINCT FROM prev.submission_id
           OR p.previous_score_percent IS DISTINCT FROM prev.score_percent
           OR p.delta_percent_points IS DISTINCT FROM (p.score_percent - prev.score_percent)
           OR (p.attempt_number = 1) IS DISTINCT FROM (prev.submission_id IS NULL)
    ) THEN RAISE EXCEPTION 'Incorrect previous attempt'; END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.student_progress
        GROUP BY student_id,test_id,test_version_id,mode
        HAVING min(attempt_number) <> 1 OR max(attempt_number) <> count(*) OR count(DISTINCT attempt_number) <> count(*)
    ) THEN RAISE EXCEPTION 'Invalid attempt numbering'; END IF;
END $$;
SELECT count(*) AS progress_rows,
       count(*) FILTER (WHERE attempt_number = 1) AS first_attempts,
       count(*) FILTER (WHERE attempt_number > 1) AS repeated_attempts,
       count(*) FILTER (WHERE delta_percent_points > 0) AS improved,
       count(*) FILTER (WHERE delta_percent_points < 0) AS declined,
       count(*) FILTER (WHERE delta_percent_points = 0) AS unchanged
FROM analytics.student_progress;
SELECT student_id, mode, attempt_number, score_percent, previous_score_percent, delta_percent_points
FROM analytics.student_progress WHERE attempt_number > 1
ORDER BY student_id,test_id,test_version_id,mode,attempt_number LIMIT 20;
ROLLBACK;
