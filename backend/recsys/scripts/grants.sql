-- Run as schema owner after creating a LOGIN role recsys_runtime with a securely set password.
BEGIN;
GRANT USAGE ON SCHEMA public, analytics, recsys TO recsys_runtime;
GRANT SELECT (id, role, is_active) ON public.users TO recsys_runtime;
GRANT SELECT (id, teacher_id) ON public.classes TO recsys_runtime;
GRANT SELECT (id, bucket, object_key, object_version_id) ON public.test_versions TO recsys_runtime;
GRANT SELECT, INSERT ON analytics.question_catalog TO recsys_runtime;
GRANT SELECT ON analytics.class_summary, analytics.class_topic_statistics TO recsys_runtime;
GRANT SELECT ON recsys.answer_observations, recsys.candidates TO recsys_runtime;
GRANT SELECT, INSERT ON recsys.processed_events TO recsys_runtime;
GRANT SELECT, INSERT, UPDATE ON recsys.submission_state TO recsys_runtime;
COMMIT;
