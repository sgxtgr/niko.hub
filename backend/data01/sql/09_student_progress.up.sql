BEGIN;
CREATE VIEW analytics.student_progress AS
WITH ordered AS (
    SELECT submission_id, student_id, test_id, test_version_id, mode,
           submitted_at, final_score, max_score, score_percent,
           row_number() OVER w AS attempt_number,
           lag(submission_id) OVER w AS previous_submission_id,
           lag(score_percent) OVER w AS previous_score_percent
    FROM analytics.submission_scores
    WHERE score_status = 'complete' AND score_percent IS NOT NULL
    WINDOW w AS (PARTITION BY student_id, test_id, test_version_id, mode
                 ORDER BY submitted_at, submission_id)
)
SELECT *, score_percent - previous_score_percent AS delta_percent_points
FROM ordered;
REVOKE ALL ON analytics.student_progress FROM PUBLIC;
COMMIT;
