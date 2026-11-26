BEGIN;
CREATE VIEW analytics.class_literacy AS
SELECT m.class_id, a.literacy_area,
       count(DISTINCT a.student_id) AS student_count,
       count(DISTINCT a.submission_id) AS submission_count,
       count(*) AS answer_count,
       sum(a.earned_score) AS earned_score,
       sum(a.max_score) AS max_score,
       round(avg(a.earned_score), 2) AS average_raw_score,
       round(100.0 * sum(a.earned_score) / nullif(sum(a.max_score), 0), 2) AS score_percent
FROM analytics.complete_answers a
JOIN public.class_memberships m ON m.student_id = a.student_id
JOIN public.users u ON u.id = m.student_id AND u.role = 'student'
GROUP BY m.class_id, a.literacy_area;

CREATE VIEW analytics.class_topic_statistics AS
SELECT m.class_id, a.literacy_area, a.topic,
       count(DISTINCT a.student_id) AS student_count,
       count(DISTINCT a.submission_id) AS submission_count,
       count(*) AS answer_count,
       sum(a.earned_score) AS earned_score,
       sum(a.max_score) AS max_score,
       round(avg(a.earned_score), 2) AS average_raw_score,
       round(100.0 * sum(a.earned_score) / nullif(sum(a.max_score), 0), 2) AS score_percent
FROM analytics.complete_answers a
JOIN public.class_memberships m ON m.student_id = a.student_id
JOIN public.users u ON u.id = m.student_id AND u.role = 'student'
GROUP BY m.class_id, a.literacy_area, a.topic;
REVOKE ALL ON analytics.class_literacy, analytics.class_topic_statistics FROM PUBLIC;
COMMIT;
