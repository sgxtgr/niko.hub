\echo [DATA-01] Stage 2.2 checks
BEGIN;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM analytics.class_topic_statistics WHERE score_percent IS NULL OR score_percent NOT BETWEEN 0 AND 100 OR answer_count < 1 OR student_count < 1 OR max_score <= 0) OR EXISTS (SELECT 1 FROM analytics.class_literacy WHERE score_percent IS NULL OR score_percent NOT BETWEEN 0 AND 100 OR answer_count < 1 OR student_count < 1 OR max_score <= 0) THEN
        RAISE EXCEPTION 'Invalid aggregate values';
    END IF;
    IF EXISTS (
        WITH expected AS (
            SELECT m.class_id, a.literacy_area, a.topic, count(*) AS answer_count,
                   sum(a.earned_score) AS earned_score, sum(a.max_score) AS max_score,
                   count(DISTINCT a.student_id) AS student_count,
                   count(DISTINCT a.submission_id) AS submission_count
            FROM public.class_memberships m JOIN public.users u ON u.id=m.student_id AND u.role='student'
            JOIN analytics.complete_answers a ON a.student_id=m.student_id
            GROUP BY m.class_id,a.literacy_area,a.topic
        )
        SELECT 1 FROM expected e FULL JOIN analytics.class_topic_statistics t USING(class_id,literacy_area,topic)
        WHERE e.answer_count IS DISTINCT FROM t.answer_count OR e.earned_score IS DISTINCT FROM t.earned_score
           OR e.max_score IS DISTINCT FROM t.max_score OR e.student_count IS DISTINCT FROM t.student_count
           OR e.submission_count IS DISTINCT FROM t.submission_count
    ) THEN RAISE EXCEPTION 'Topic aggregates differ from source'; END IF;
    IF EXISTS (
        WITH totals AS (SELECT class_id,literacy_area,sum(answer_count) AS answer_count,sum(earned_score) AS earned_score,sum(max_score) AS max_score FROM analytics.class_topic_statistics GROUP BY class_id,literacy_area)
        SELECT 1 FROM totals t FULL JOIN analytics.class_literacy l USING(class_id,literacy_area)
        WHERE t.answer_count IS DISTINCT FROM l.answer_count OR t.earned_score IS DISTINCT FROM l.earned_score OR t.max_score IS DISTINCT FROM l.max_score
    ) THEN RAISE EXCEPTION 'Literacy and topic totals differ'; END IF;
    IF EXISTS (SELECT 1 FROM analytics.class_topic_statistics WHERE score_percent IS DISTINCT FROM round(100.0*earned_score/nullif(max_score,0),2)) OR EXISTS (SELECT 1 FROM analytics.class_literacy WHERE score_percent IS DISTINCT FROM round(100.0*earned_score/nullif(max_score,0),2)) THEN RAISE EXCEPTION 'Incorrect percentage'; END IF;
END $$;
SELECT count(*) AS literacy_rows, sum(answer_count) AS literacy_answers FROM analytics.class_literacy;
SELECT count(*) AS topic_rows, sum(answer_count) AS topic_answers FROM analytics.class_topic_statistics;
SELECT c.class_name,t.literacy_area,t.topic,t.answer_count,t.score_percent
FROM analytics.class_topic_statistics t JOIN analytics.class_summary c USING(class_id)
ORDER BY c.class_name,t.score_percent,t.literacy_area,t.topic LIMIT 20;
ROLLBACK;
