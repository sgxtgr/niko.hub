BEGIN;
CREATE VIEW analytics.question_statistics AS
SELECT v.test_id, q.test_version_id, q.question_id, q.literacy_area, q.topic,
       q.max_score, count(a.submission_id) AS answer_count,
       count(DISTINCT a.student_id) AS student_count,
       count(*) FILTER (WHERE a.earned_score = q.max_score) AS full_score_count,
       coalesce(sum(a.earned_score), 0) AS earned_score,
       round(avg(a.earned_score), 2) AS average_raw_score,
       round(100.0 * sum(a.earned_score) / nullif(count(a.submission_id) * q.max_score, 0), 2) AS score_percent
FROM analytics.question_catalog q
JOIN public.test_versions v ON v.id = q.test_version_id
LEFT JOIN analytics.complete_answers a ON a.test_version_id = q.test_version_id AND a.question_id = q.question_id
GROUP BY v.test_id, q.test_version_id, q.question_id, q.literacy_area, q.topic, q.max_score;

CREATE VIEW analytics.test_statistics AS
SELECT v.test_id, v.id AS test_version_id, v.version_number, v.title,
       count(s.submission_id) AS submission_count,
       count(DISTINCT s.student_id) AS student_count,
       count(*) FILTER (WHERE s.score_status = 'complete') AS complete_submission_count,
       round(avg(s.final_score), 2) AS average_raw_score,
       round(avg(s.score_percent), 2) AS average_score_percent
FROM public.test_versions v
LEFT JOIN analytics.submission_scores s ON s.test_version_id = v.id AND s.test_id = v.test_id
GROUP BY v.test_id, v.id, v.version_number, v.title;

CREATE VIEW analytics.mode_comparison AS
SELECT v.test_id, v.id AS test_version_id, m.mode,
       count(s.submission_id) AS submission_count,
       count(DISTINCT s.student_id) AS student_count,
       count(*) FILTER (WHERE s.score_status = 'complete') AS complete_submission_count,
       round(avg(s.final_score), 2) AS average_raw_score,
       round(avg(s.score_percent), 2) AS average_score_percent
FROM public.test_versions v
CROSS JOIN (VALUES ('practice'), ('simulation')) AS m(mode)
LEFT JOIN analytics.submission_scores s ON s.test_version_id = v.id AND s.test_id = v.test_id AND s.mode = m.mode
GROUP BY v.test_id, v.id, m.mode;
REVOKE ALL ON analytics.question_statistics, analytics.test_statistics, analytics.mode_comparison FROM PUBLIC;
COMMIT;
