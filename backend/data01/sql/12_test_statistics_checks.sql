\echo [DATA-01] Stage 2.4 checks
BEGIN;
DO $$
BEGIN
    IF (SELECT count(*) FROM analytics.question_statistics) <> (SELECT count(*) FROM analytics.question_catalog)
       OR (SELECT count(*) FROM analytics.test_statistics) <> (SELECT count(*) FROM public.test_versions)
       OR (SELECT count(*) FROM analytics.mode_comparison) <> 2 * (SELECT count(*) FROM public.test_versions) THEN
        RAISE EXCEPTION 'Unexpected reporting row count';
    END IF;
    IF (SELECT coalesce(sum(answer_count),0) FROM analytics.question_statistics) <> (SELECT count(*) FROM analytics.complete_answers)
       OR (SELECT coalesce(sum(earned_score),0) FROM analytics.question_statistics) <> (SELECT coalesce(sum(earned_score),0) FROM analytics.complete_answers) THEN
        RAISE EXCEPTION 'Question totals mismatch';
    END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.question_statistics q
        LEFT JOIN LATERAL (
            SELECT count(*) AS n, count(DISTINCT a.student_id) AS students,
                   count(*) FILTER (WHERE a.earned_score = q.max_score) AS full_n,
                   round(100.0 * sum(a.earned_score) / nullif(sum(a.max_score),0),2) AS pct
            FROM analytics.complete_answers a
            WHERE a.test_version_id = q.test_version_id AND a.question_id = q.question_id
        ) x ON true
        WHERE q.answer_count <> x.n OR q.student_count <> x.students OR q.full_score_count <> x.full_n
           OR q.score_percent IS DISTINCT FROM x.pct
           OR q.score_percent NOT BETWEEN 0 AND 100
    ) THEN RAISE EXCEPTION 'Question aggregate mismatch'; END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.test_statistics t
        LEFT JOIN LATERAL (
            SELECT count(*) AS n, count(DISTINCT s.student_id) AS students,
                   count(*) FILTER (WHERE s.score_status = 'complete') AS complete_n,
                   round(avg(s.final_score),2) AS raw_avg, round(avg(s.score_percent),2) AS pct
            FROM analytics.submission_scores s WHERE s.test_version_id = t.test_version_id
        ) x ON true
        WHERE t.submission_count <> x.n OR t.student_count <> x.students OR t.complete_submission_count <> x.complete_n
           OR t.average_raw_score IS DISTINCT FROM x.raw_avg OR t.average_score_percent IS DISTINCT FROM x.pct
           OR t.average_score_percent NOT BETWEEN 0 AND 100
    ) THEN RAISE EXCEPTION 'Test aggregate mismatch'; END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.mode_comparison m
        LEFT JOIN LATERAL (
            SELECT count(*) AS n, count(DISTINCT s.student_id) AS students,
                   count(*) FILTER (WHERE s.score_status = 'complete') AS complete_n,
                   round(avg(s.final_score),2) AS raw_avg, round(avg(s.score_percent),2) AS pct
            FROM analytics.submission_scores s WHERE s.test_version_id = m.test_version_id AND s.mode = m.mode
        ) x ON true
        WHERE m.submission_count <> x.n OR m.student_count <> x.students OR m.complete_submission_count <> x.complete_n
           OR m.average_raw_score IS DISTINCT FROM x.raw_avg OR m.average_score_percent IS DISTINCT FROM x.pct
           OR m.average_score_percent NOT BETWEEN 0 AND 100
    ) THEN RAISE EXCEPTION 'Mode aggregate mismatch'; END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.test_statistics t JOIN (
            SELECT test_version_id, sum(submission_count) AS n, sum(complete_submission_count) AS complete_n
            FROM analytics.mode_comparison GROUP BY test_version_id
        ) m USING (test_version_id)
        WHERE t.submission_count <> m.n OR t.complete_submission_count <> m.complete_n
    ) THEN RAISE EXCEPTION 'Mode reconciliation failed'; END IF;
END $$;
SELECT count(*) AS question_rows, sum(answer_count) AS question_answers FROM analytics.question_statistics;
SELECT count(*) AS test_rows, sum(submission_count) AS submissions, sum(complete_submission_count) AS complete_submissions FROM analytics.test_statistics;
SELECT count(*) AS mode_rows FROM analytics.mode_comparison;
SELECT mode, sum(submission_count) AS submissions, sum(complete_submission_count) AS complete_submissions FROM analytics.mode_comparison GROUP BY mode ORDER BY mode;
SELECT question_id, literacy_area, topic, answer_count, score_percent FROM analytics.question_statistics ORDER BY score_percent NULLS LAST, test_version_id, question_id LIMIT 20;
ROLLBACK;
