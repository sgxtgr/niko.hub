BEGIN;

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL CHECK (length(btrim(email)) > 0),
    password_hash text NOT NULL CHECK (length(password_hash) > 0),
    display_name text NOT NULL CHECK (length(btrim(display_name)) > 0),
    role text NOT NULL CHECK (role IN ('student', 'teacher', 'admin')),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_ci_uidx ON users (lower(email));
CREATE INDEX users_role_idx ON users (role, id);

CREATE TABLE auth_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id),
    refresh_token_hash bytea NOT NULL UNIQUE CHECK (octet_length(refresh_token_hash) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    CHECK (expires_at > created_at AND expires_at <= created_at + interval '168 hours'),
    CHECK (last_seen_at >= created_at),
    CHECK (revoked_at >= created_at)
);

CREATE INDEX auth_sessions_user_idx ON auth_sessions (user_id);

CREATE TABLE classes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    teacher_id uuid NOT NULL REFERENCES users (id),
    name text NOT NULL CHECK (length(btrim(name)) BETWEEN 1 AND 120),
    invite_code text NOT NULL UNIQUE CHECK (invite_code ~ '^[A-Z0-9]{8,32}$'),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX classes_teacher_idx ON classes (teacher_id, id);

CREATE TABLE class_memberships (
    class_id uuid NOT NULL REFERENCES classes (id),
    student_id uuid NOT NULL REFERENCES users (id),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (class_id, student_id)
);

CREATE INDEX class_memberships_student_idx ON class_memberships (student_id);

CREATE TABLE tests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    current_version_id uuid,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE test_versions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    test_id uuid NOT NULL REFERENCES tests (id),
    version_number integer NOT NULL CHECK (version_number > 0),
    title text NOT NULL CHECK (length(btrim(title)) BETWEEN 1 AND 200),
    bucket text NOT NULL CHECK (length(bucket) > 0),
    object_key text NOT NULL CHECK (length(object_key) > 0),
    object_version_id text NOT NULL CHECK (length(object_version_id) > 0 AND object_version_id <> 'null'),
    size_bytes integer NOT NULL CHECK (size_bytes BETWEEN 1 AND 2000000),
    duration_seconds integer NOT NULL CHECK (duration_seconds > 0),
    created_by uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (test_id, id),
    UNIQUE (test_id, version_number),
    UNIQUE (bucket, object_key, object_version_id)
);

ALTER TABLE tests ADD CONSTRAINT tests_current_version_fk
    FOREIGN KEY (id, current_version_id) REFERENCES test_versions (test_id, id);

CREATE TABLE test_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id uuid NOT NULL REFERENCES users (id),
    test_id uuid NOT NULL,
    test_version_id uuid NOT NULL,
    mode text NOT NULL CHECK (mode IN ('practice', 'simulation')),
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'submitted', 'expired')),
    started_at timestamptz NOT NULL DEFAULT now(),
    deadline_at timestamptz,
    closed_at timestamptz,
    FOREIGN KEY (test_id, test_version_id) REFERENCES test_versions (test_id, id),
    CHECK ((mode = 'simulation') = (deadline_at IS NOT NULL)),
    CHECK (deadline_at > started_at),
    CHECK ((status = 'active') = (closed_at IS NULL)),
    CHECK (closed_at >= started_at)
);

CREATE UNIQUE INDEX test_sessions_one_active_uidx
    ON test_sessions (student_id, test_id) WHERE status = 'active';
CREATE INDEX test_sessions_student_idx ON test_sessions (student_id, started_at);
CREATE INDEX test_sessions_version_idx ON test_sessions (test_id, test_version_id);

CREATE TABLE proctoring_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id uuid NOT NULL REFERENCES test_sessions (id),
    event_type text NOT NULL CHECK (event_type IN ('visibility_hidden', 'blur', 'clipboard_blocked', 'heartbeat')),
    occurred_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX proctoring_events_session_idx ON proctoring_events (session_id, occurred_at);

CREATE TABLE submissions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id uuid NOT NULL UNIQUE REFERENCES test_sessions (id),
    submitted_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE submission_answers (
    submission_id uuid NOT NULL REFERENCES submissions (id),
    question_id text NOT NULL CHECK (length(btrim(question_id)) > 0),
    value text NOT NULL,
    answer_type text NOT NULL CHECK (answer_type IN ('short', 'extended')),
    auto_score integer CHECK (auto_score >= 0),
    PRIMARY KEY (submission_id, question_id),
    CHECK ((answer_type = 'short') = (auto_score IS NOT NULL))
);

CREATE TABLE answer_grades (
    submission_id uuid NOT NULL,
    question_id text NOT NULL,
    criterion_id text NOT NULL CHECK (length(btrim(criterion_id)) > 0),
    teacher_id uuid NOT NULL REFERENCES users (id),
    score integer NOT NULL CHECK (score >= 0),
    graded_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (submission_id, question_id, criterion_id),
    FOREIGN KEY (submission_id, question_id)
        REFERENCES submission_answers (submission_id, question_id)
);

CREATE TABLE idempotency_keys (
    user_id uuid NOT NULL REFERENCES users (id),
    operation text NOT NULL CHECK (length(operation) > 0),
    key uuid NOT NULL,
    request_hash bytea NOT NULL CHECK (octet_length(request_hash) = 32),
    http_status smallint NOT NULL CHECK (http_status BETWEEN 200 AND 299),
    response_body jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL DEFAULT (now() + interval '24 hours'),
    PRIMARY KEY (user_id, operation, key),
    CHECK (expires_at > created_at)
);

CREATE INDEX idempotency_keys_expiry_idx ON idempotency_keys (expires_at);

CREATE VIEW audit_test_summary AS
SELECT s.mode, count(*) AS submission_count, count(DISTINCT s.student_id) AS student_count
FROM submissions AS submission
JOIN test_sessions AS s ON s.id = submission.session_id
GROUP BY s.mode
HAVING count(DISTINCT s.student_id) >= 5;

COMMIT;
