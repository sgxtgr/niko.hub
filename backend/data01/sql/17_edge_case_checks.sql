\echo [DATA-01] Stage 5.1 edge cases
BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '120s';
DO $$
DECLARE
 c uuid; teacher uuid; student uuid; t uuid; v uuid; sess uuid; sub uuid;
 i integer; s uuid; st text; n bigint;
BEGIN
 INSERT INTO public.users(email,password_hash,display_name,role) VALUES ('edge-teacher-'||gen_random_uuid()||'@example.invalid','fixture','Edge teacher','teacher') RETURNING id INTO teacher;
 INSERT INTO public.users(email,password_hash,display_name,role) VALUES ('edge-student-'||gen_random_uuid()||'@example.invalid','fixture','Edge student','student') RETURNING id INTO student;
 INSERT INTO public.classes(teacher_id,name,invite_code) VALUES (teacher,'Edge fixture',upper(replace(gen_random_uuid()::text,'-',''))) RETURNING id INTO c;
 IF NOT EXISTS (SELECT 1 FROM analytics.class_summary WHERE class_id=c AND student_count=0 AND submission_count=0 AND average_score_percent IS NULL AND activity_percent IS NULL) THEN RAISE EXCEPTION 'Empty class'; END IF;
 INSERT INTO public.class_memberships(class_id,student_id) VALUES(c,student);
 IF NOT EXISTS (SELECT 1 FROM analytics.class_summary WHERE class_id=c AND student_count=1 AND participating_student_count=0 AND activity_percent=0 AND average_score_percent IS NULL) THEN RAISE EXCEPTION 'Student without attempts'; END IF;
 INSERT INTO public.tests DEFAULT VALUES RETURNING id INTO t;
 INSERT INTO public.test_versions(test_id,version_number,title,bucket,object_key,object_version_id,size_bytes,duration_seconds,created_by) VALUES(t,1,'Edge fixture','fixture',gen_random_uuid()::text,'fixture',1,60,teacher) RETURNING id INTO v;
 INSERT INTO analytics.question_catalog VALUES(v,'q1','mathematical','quantities',2),(v,'q2','mathematical','quantities',2);
 IF NOT EXISTS (SELECT 1 FROM analytics.question_statistics WHERE test_version_id=v AND answer_count=0 AND score_percent IS NULL) THEN RAISE EXCEPTION 'Unanswered question'; END IF;
 INSERT INTO public.test_sessions(student_id,test_id,test_version_id,mode,status,closed_at) VALUES(student,t,v,'practice','submitted',now()) RETURNING id INTO sess;
 INSERT INTO public.submissions(session_id) VALUES(sess) RETURNING id INTO sub;
 INSERT INTO public.submission_answers VALUES(sub,'q1','fixture','short',1),(sub,'q2','fixture','short',2);
 IF NOT EXISTS (SELECT 1 FROM analytics.submission_scores WHERE submission_id=sub AND score_status='complete' AND final_score=3 AND score_percent=75) THEN RAISE EXCEPTION 'Baseline score'; END IF;
 IF NOT EXISTS (SELECT 1 FROM analytics.mode_comparison WHERE test_version_id=v AND mode='simulation' AND submission_count=0 AND average_score_percent IS NULL) THEN RAISE EXCEPTION 'Empty mode'; END IF;
 DELETE FROM public.class_memberships WHERE class_id=c AND student_id=student;
 IF NOT EXISTS (SELECT 1 FROM analytics.class_summary WHERE class_id=c AND submission_count=0) OR NOT EXISTS (SELECT 1 FROM analytics.student_progress WHERE submission_id=sub) THEN RAISE EXCEPTION 'Membership removal/history'; END IF;
 FOR i IN 1..5 LOOP
   CASE i
    WHEN 1 THEN DELETE FROM analytics.question_catalog WHERE test_version_id=v AND question_id='q2'; st:='missing_metadata';
    WHEN 2 THEN INSERT INTO analytics.question_catalog VALUES(v,'q2','mathematical','quantities',2); UPDATE public.submission_answers SET auto_score=3 WHERE submission_id=sub AND question_id='q2'; st:='invalid_score';
    WHEN 3 THEN DELETE FROM public.submission_answers WHERE submission_id=sub AND question_id='q2'; st:='incomplete_answers';
    WHEN 4 THEN INSERT INTO public.submission_answers VALUES(sub,'q2','fixture','extended',NULL); st:='manual_review_unverified';
    WHEN 5 THEN INSERT INTO public.answer_grades(submission_id,question_id,criterion_id,teacher_id,score) VALUES(sub,'q2','fixture',teacher,2); st:='manual_review_unverified';
   END CASE;
   IF NOT EXISTS (SELECT 1 FROM analytics.submission_scores WHERE submission_id=sub AND score_status=st AND final_score IS NULL AND score_percent IS NULL) OR EXISTS (SELECT 1 FROM analytics.complete_answers WHERE submission_id=sub) OR EXISTS (SELECT 1 FROM analytics.student_progress WHERE submission_id=sub) THEN RAISE EXCEPTION 'Unexpected classification: %',st; END IF;
   RAISE NOTICE 'PASS: % (case %)',st,i;
 END LOOP;
 -- Isolate audit groups without deleting original rows: temporarily move all existing
 -- simulation sessions to practice, clearing the required deadline.
 UPDATE public.test_sessions SET mode='practice',deadline_at=NULL WHERE mode='simulation';
 FOR i IN 1..5 LOOP
   INSERT INTO public.users(email,password_hash,display_name,role) VALUES ('edge-audit-'||gen_random_uuid()||'@example.invalid','fixture','Edge audit','student') RETURNING id INTO s;
   INSERT INTO public.test_sessions(student_id,test_id,test_version_id,mode,status,deadline_at,closed_at) VALUES(s,t,v,'simulation','submitted',now()+interval '1 hour',now()) RETURNING id INTO sess;
   INSERT INTO public.submissions(session_id) VALUES(sess);
   IF i=4 AND EXISTS (SELECT 1 FROM audit.aggregated_statistics WHERE mode='simulation') THEN RAISE EXCEPTION 'Audit threshold 4'; END IF;
   IF i=5 AND NOT EXISTS (SELECT 1 FROM audit.aggregated_statistics WHERE mode='simulation' AND student_count=5 AND submission_count=5) THEN RAISE EXCEPTION 'Audit threshold 5'; END IF;
 END LOOP;
 RAISE NOTICE 'PASS: audit thresholds 4 and 5';
END $$;
ROLLBACK;
\echo [DATA-01] Stage 5.1 checks passed
