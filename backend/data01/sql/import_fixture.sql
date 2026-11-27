-- DATA-01 / ARCH-01 integration test.
-- Run ONLY against the separate, empty a disposable empty database database.
-- Invoke via: psql -X -v ON_ERROR_STOP=1 --single-transaction -f <this-file>
-- Run psql with the dataset directory as its working directory.
-- All synthetic emails use .invalid; no real student data.

\echo [DATA-01] Loading synthetic fixture CSV files into a disposable empty database...

-- Order matters because the DDL defines foreign keys.
\copy public.users (id, email, password_hash, display_name, role, is_active, created_at) FROM 'users.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')
\copy public.classes (id, teacher_id, name, invite_code, created_at) FROM 'classes.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')
\copy public.class_memberships (class_id, student_id, joined_at) FROM 'class_memberships.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')

-- tests.current_version_id is NULL in the generated CSV; fill it AFTER versions load.
\copy public.tests (id, current_version_id, created_at) FROM 'tests.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')
\copy public.test_versions (id, test_id, version_number, title, bucket, object_key, object_version_id, size_bytes, duration_seconds, created_by, created_at) FROM 'test_versions.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')

UPDATE public.tests AS t
SET current_version_id = v.id
FROM public.test_versions AS v
WHERE v.test_id = t.id AND v.version_number = 1;

\copy public.test_sessions (id, student_id, test_id, test_version_id, mode, status, started_at, deadline_at, closed_at) FROM 'test_sessions.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')
\copy public.submissions (id, session_id, submitted_at) FROM 'submissions.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')
\copy public.submission_answers (submission_id, question_id, value, answer_type, auto_score) FROM 'submission_answers.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')

-- Check post-load consistency; any error rolls back the whole import with --single-transaction.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.tests WHERE current_version_id IS NULL) THEN
        RAISE EXCEPTION 'Some tests have no current_version_id';
    END IF;
    IF EXISTS (
        SELECT 1 FROM public.test_sessions s
        LEFT JOIN public.submissions sub ON sub.session_id = s.id
        WHERE s.status = 'submitted' AND sub.id IS NULL
    ) THEN
        RAISE EXCEPTION 'A submitted test session is missing its submission';
    END IF;
END $$;

\echo [DATA-01] Row counts
SELECT 'users' AS table_name, count(*) AS rows FROM public.users
UNION ALL SELECT 'classes', count(*) FROM public.classes
UNION ALL SELECT 'class_memberships', count(*) FROM public.class_memberships
UNION ALL SELECT 'tests', count(*) FROM public.tests
UNION ALL SELECT 'test_versions', count(*) FROM public.test_versions
UNION ALL SELECT 'test_sessions', count(*) FROM public.test_sessions
UNION ALL SELECT 'submissions', count(*) FROM public.submissions
UNION ALL SELECT 'submission_answers', count(*) FROM public.submission_answers;

\echo [DATA-01] Existing audit view results:
SELECT * FROM public.audit_test_summary ORDER BY mode;
\echo [DATA-01] Import and checks finished (COMMIT happens if there were no errors).
