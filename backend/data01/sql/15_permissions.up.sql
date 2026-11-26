BEGIN;
-- Cluster-wide group roles; validate existing attributes.
DO $$
DECLARE n text; r record;
BEGIN
 FOREACH n IN ARRAY ARRAY['niko_data01_analytics_reader','niko_data01_audit_reader'] LOOP
  SELECT * INTO r FROM pg_roles WHERE rolname=n;
  IF NOT FOUND THEN
   EXECUTE format('CREATE ROLE %I NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS',n);
  ELSIF r.rolcanlogin OR r.rolsuper OR r.rolcreatedb OR r.rolcreaterole OR r.rolinherit OR r.rolreplication OR r.rolbypassrls THEN
   RAISE EXCEPTION 'Unsafe existing role: %',n;
  END IF;
 END LOOP;
END $$;
GRANT USAGE ON SCHEMA analytics TO niko_data01_analytics_reader;
GRANT SELECT ON analytics.submission_scores,
    analytics.complete_answers,
    analytics.class_summary,
    analytics.class_literacy,
    analytics.class_topic_statistics,
    analytics.student_progress,
    analytics.question_statistics,
    analytics.test_statistics,
    analytics.mode_comparison TO niko_data01_analytics_reader;
GRANT USAGE ON SCHEMA audit TO niko_data01_audit_reader;
GRANT SELECT ON audit.aggregated_statistics TO niko_data01_audit_reader;
COMMIT;
