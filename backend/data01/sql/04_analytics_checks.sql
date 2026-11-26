SELECT score_status, count(*) FROM analytics.submission_scores GROUP BY score_status;
SELECT count(*) AS submissions, count(final_score) AS final_scores FROM analytics.submission_scores;
DO $$ BEGIN
 IF (SELECT count(*) FROM analytics.submission_scores) <> (SELECT count(*) FROM public.submissions) THEN
   RAISE EXCEPTION 'Submission count mismatch';
 END IF;
 IF EXISTS (SELECT 1 FROM analytics.submission_scores WHERE score_percent NOT BETWEEN 0 AND 100 OR (score_status <> 'complete' AND final_score IS NOT NULL)) THEN
   RAISE EXCEPTION 'Invalid final score';
 END IF;
END $$;
