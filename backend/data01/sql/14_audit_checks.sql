\echo [DATA-01] Stage 3 checks
BEGIN;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM audit.aggregated_statistics WHERE student_count < 5 OR submission_count < student_count OR mode NOT IN ('practice','simulation')) THEN
        RAISE EXCEPTION 'Invalid audit aggregate';
    END IF;
    IF EXISTS (
        WITH expected AS (
            SELECT t.mode, count(*) AS submission_count, count(DISTINCT t.student_id) AS student_count
            FROM public.submissions s JOIN public.test_sessions t ON t.id = s.session_id
            GROUP BY t.mode HAVING count(DISTINCT t.student_id) >= 5
        ), differences AS (
            (SELECT * FROM expected EXCEPT ALL SELECT * FROM audit.aggregated_statistics)
            UNION ALL
            (SELECT * FROM audit.aggregated_statistics EXCEPT ALL SELECT * FROM expected)
        ) SELECT 1 FROM differences
    ) THEN RAISE EXCEPTION 'Audit aggregates differ from source'; END IF;
    IF (SELECT array_agg(column_name::text ORDER BY ordinal_position) FROM information_schema.columns WHERE table_schema='audit' AND table_name='aggregated_statistics') IS DISTINCT FROM ARRAY['mode','submission_count','student_count'] THEN
        RAISE EXCEPTION 'Unexpected audit columns';
    END IF;
    IF EXISTS (SELECT 1 FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace CROSS JOIN LATERAL aclexplode(coalesce(c.relacl, acldefault('r',c.relowner))) a WHERE n.nspname='audit' AND c.relname='aggregated_statistics' AND a.grantee=0) THEN
        RAISE EXCEPTION 'PUBLIC has audit view privileges';
    END IF;
END $$;
SELECT * FROM audit.aggregated_statistics ORDER BY mode;
ROLLBACK;
