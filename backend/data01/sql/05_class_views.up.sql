BEGIN;
CREATE VIEW analytics.complete_answers AS
SELECT s.submission_id, s.student_id, s.test_id, s.test_version_id,
       s.mode, s.submitted_at, a.question_id, q.literacy_area, q.topic,
       a.auto_score AS earned_score, q.max_score,
       round(100.0 * a.auto_score / NULLIF(q.max_score, 0), 2) AS score_percent
FROM analytics.submission_scores s
JOIN public.submission_answers a ON a.submission_id = s.submission_id
JOIN analytics.question_catalog q ON q.test_version_id = s.test_version_id
                                 AND q.question_id = a.question_id
WHERE s.score_status = 'complete' AND a.answer_type = 'short';

CREATE VIEW analytics.class_summary AS
WITH members AS (
    SELECT m.class_id, m.student_id
    FROM public.class_memberships m
    JOIN public.users u ON u.id = m.student_id AND u.role = 'student'
), membership_counts AS (
    SELECT class_id, count(*) AS student_count FROM members GROUP BY class_id
), results AS (
    SELECT m.class_id, count(DISTINCT s.student_id) AS participating_student_count,
           count(*) AS submission_count,
           count(*) FILTER (WHERE s.score_status = 'complete') AS complete_submission_count,
           round(avg(s.final_score) FILTER (WHERE s.score_status = 'complete'), 2) AS average_raw_score,
           round(avg(s.score_percent) FILTER (WHERE s.score_status = 'complete'), 2) AS average_score_percent
    FROM members m JOIN analytics.submission_scores s ON s.student_id = m.student_id
    GROUP BY m.class_id
)
SELECT c.id AS class_id, c.teacher_id, c.name AS class_name,
       coalesce(m.student_count, 0) AS student_count,
       coalesce(r.participating_student_count, 0) AS participating_student_count,
       coalesce(r.submission_count, 0) AS submission_count,
       coalesce(r.complete_submission_count, 0) AS complete_submission_count,
       r.average_raw_score, r.average_score_percent,
       round(100.0 * coalesce(r.participating_student_count, 0) / nullif(m.student_count, 0), 2) AS activity_percent
FROM public.classes c
LEFT JOIN membership_counts m ON m.class_id = c.id
LEFT JOIN results r ON r.class_id = c.id;
REVOKE ALL ON analytics.complete_answers, analytics.class_summary FROM PUBLIC;
COMMIT;
