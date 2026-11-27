BEGIN;
CREATE SCHEMA analytics;
REVOKE ALL ON SCHEMA analytics FROM PUBLIC;
CREATE TABLE analytics.question_catalog (
    test_version_id uuid NOT NULL REFERENCES public.test_versions(id),
    question_id text NOT NULL CHECK (btrim(question_id) <> ''),
    literacy_area text NOT NULL CHECK (btrim(literacy_area) <> ''),
    topic text NOT NULL CHECK (btrim(topic) <> ''),
    max_score integer NOT NULL CHECK (max_score > 0),
    PRIMARY KEY (test_version_id, question_id)
);
REVOKE ALL ON analytics.question_catalog FROM PUBLIC;
COMMIT;
