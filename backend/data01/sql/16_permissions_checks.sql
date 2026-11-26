\echo [DATA-01] Stage 4 checks
BEGIN;
SET LOCAL ROLE niko_data01_analytics_reader;
SELECT current_user;
SELECT count(*) AS submission_scores_rows FROM analytics.submission_scores;
SELECT count(*) AS complete_answers_rows FROM analytics.complete_answers;
SELECT count(*) AS class_summary_rows FROM analytics.class_summary;
SELECT count(*) AS class_literacy_rows FROM analytics.class_literacy;
SELECT count(*) AS class_topic_statistics_rows FROM analytics.class_topic_statistics;
SELECT count(*) AS student_progress_rows FROM analytics.student_progress;
SELECT count(*) AS question_statistics_rows FROM analytics.question_statistics;
SELECT count(*) AS test_statistics_rows FROM analytics.test_statistics;
SELECT count(*) AS mode_comparison_rows FROM analytics.mode_comparison;
DO $$
DECLARE r record; c record; privilege_name text;
BEGIN
    IF has_schema_privilege(current_user, 'public', 'CREATE') OR has_schema_privilege(current_user, 'analytics', 'CREATE') OR has_schema_privilege(current_user, 'audit', 'CREATE') OR has_database_privilege(current_user, current_database(), 'CREATE') THEN
        RAISE EXCEPTION 'Unexpected persistent CREATE privilege';
    END IF;
    FOR r IN SELECT n.nspname, t.relname, t.oid FROM pg_class t JOIN pg_namespace n ON n.oid=t.relnamespace WHERE n.nspname IN ('public','analytics','audit') AND t.relkind IN ('r','p','v','m','f') LOOP
        IF NOT (r.nspname = 'analytics' AND r.relname IN ('submission_scores','complete_answers','class_summary','class_literacy','class_topic_statistics','student_progress','question_statistics','test_statistics','mode_comparison')) THEN
            IF has_table_privilege(current_user,r.oid,'SELECT') OR has_any_column_privilege(current_user,r.oid,'SELECT') THEN
                RAISE EXCEPTION 'Unexpected read access: %.%',r.nspname,r.relname;
            END IF;
        END IF;
        FOREACH privilege_name IN ARRAY ARRAY['INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER','MAINTAIN'] LOOP
            IF has_table_privilege(current_user,r.oid,privilege_name) THEN
                RAISE EXCEPTION 'Unexpected % access: %.%',privilege_name,r.nspname,r.relname;
            END IF;
        END LOOP;
        IF has_any_column_privilege(current_user,r.oid,'INSERT,UPDATE,REFERENCES') THEN
            RAISE EXCEPTION 'Unexpected column write access: %.%',r.nspname,r.relname;
        END IF;
    END LOOP;
    BEGIN
        EXECUTE 'SELECT * FROM public.users';
        RAISE EXCEPTION 'Forbidden query succeeded: SELECT * FROM public.users';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;
    BEGIN
        EXECUTE 'SELECT * FROM audit.aggregated_statistics';
        RAISE EXCEPTION 'Forbidden query succeeded: SELECT * FROM audit.aggregated_statistics';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;
END $$;
RESET ROLE;
SET LOCAL ROLE niko_data01_audit_reader;
SELECT current_user;
SELECT count(*) AS aggregated_statistics_rows FROM audit.aggregated_statistics;
DO $$
DECLARE r record; c record; privilege_name text;
BEGIN
    IF has_schema_privilege(current_user, 'public', 'CREATE') OR has_schema_privilege(current_user, 'analytics', 'CREATE') OR has_schema_privilege(current_user, 'audit', 'CREATE') OR has_database_privilege(current_user, current_database(), 'CREATE') THEN
        RAISE EXCEPTION 'Unexpected persistent CREATE privilege';
    END IF;
    FOR r IN SELECT n.nspname, t.relname, t.oid FROM pg_class t JOIN pg_namespace n ON n.oid=t.relnamespace WHERE n.nspname IN ('public','analytics','audit') AND t.relkind IN ('r','p','v','m','f') LOOP
        IF NOT (r.nspname = 'audit' AND r.relname IN ('aggregated_statistics')) THEN
            IF has_table_privilege(current_user,r.oid,'SELECT') OR has_any_column_privilege(current_user,r.oid,'SELECT') THEN
                RAISE EXCEPTION 'Unexpected read access: %.%',r.nspname,r.relname;
            END IF;
        END IF;
        FOREACH privilege_name IN ARRAY ARRAY['INSERT','UPDATE','DELETE','TRUNCATE','REFERENCES','TRIGGER','MAINTAIN'] LOOP
            IF has_table_privilege(current_user,r.oid,privilege_name) THEN
                RAISE EXCEPTION 'Unexpected % access: %.%',privilege_name,r.nspname,r.relname;
            END IF;
        END LOOP;
        IF has_any_column_privilege(current_user,r.oid,'INSERT,UPDATE,REFERENCES') THEN
            RAISE EXCEPTION 'Unexpected column write access: %.%',r.nspname,r.relname;
        END IF;
    END LOOP;
    BEGIN
        EXECUTE 'SELECT * FROM public.users';
        RAISE EXCEPTION 'Forbidden query succeeded: SELECT * FROM public.users';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;
    BEGIN
        EXECUTE 'SELECT * FROM analytics.student_progress';
        RAISE EXCEPTION 'Forbidden query succeeded: SELECT * FROM analytics.student_progress';
    EXCEPTION WHEN insufficient_privilege THEN NULL;
    END;
END $$;
RESET ROLE;
ROLLBACK;
\echo [DATA-01] Stage 4 checks passed
