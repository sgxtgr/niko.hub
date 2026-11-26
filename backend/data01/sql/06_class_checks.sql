\echo [DATA-01] Stage 2.1 checks
BEGIN ISOLATION LEVEL REPEATABLE READ;
DO $$
BEGIN
    IF (SELECT count(*) FROM analytics.class_summary) <> (SELECT count(*) FROM public.classes) THEN
        RAISE EXCEPTION 'Class coverage mismatch';
    END IF;
    IF EXISTS (SELECT 1 FROM analytics.class_summary WHERE participating_student_count > student_count OR complete_submission_count > submission_count OR activity_percent NOT BETWEEN 0 AND 100 OR average_score_percent NOT BETWEEN 0 AND 100) THEN
        RAISE EXCEPTION 'Invalid class metrics';
    END IF;
    IF EXISTS (SELECT 1 FROM analytics.complete_answers GROUP BY submission_id, question_id HAVING count(*) <> 1) THEN
        RAISE EXCEPTION 'Duplicate answers';
    END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.submission_scores s
        LEFT JOIN (SELECT submission_id, count(*) AS n, sum(earned_score) AS earned, sum(max_score) AS maximum FROM analytics.complete_answers GROUP BY submission_id) a USING (submission_id)
        WHERE s.score_status = 'complete' AND (a.n IS DISTINCT FROM s.expected_count OR a.earned IS DISTINCT FROM s.final_score OR a.maximum IS DISTINCT FROM s.max_score)
    ) THEN RAISE EXCEPTION 'Answer totals mismatch'; END IF;
    IF EXISTS (
        SELECT 1 FROM analytics.class_summary c
        CROSS JOIN LATERAL (SELECT count(*) AS n FROM public.class_memberships m JOIN public.users u ON u.id=m.student_id WHERE m.class_id=c.class_id AND u.role='student') x
        WHERE c.student_count <> x.n
    ) THEN RAISE EXCEPTION 'Membership mismatch'; END IF;
    IF EXISTS (SELECT 1 FROM analytics.class_summary WHERE student_count = 0 AND (submission_count <> 0 OR average_score_percent IS NOT NULL OR activity_percent IS NOT NULL)) THEN
        RAISE EXCEPTION 'Empty class metrics mismatch';
    END IF;
END $$;
SELECT count(*) AS complete_answers FROM analytics.complete_answers;
SELECT count(*) AS classes, sum(student_count) AS memberships, sum(submission_count) AS class_submissions FROM analytics.class_summary;
SELECT class_name, student_count, participating_student_count, submission_count, complete_submission_count, average_score_percent, activity_percent FROM analytics.class_summary ORDER BY class_name, class_id;
ROLLBACK;
