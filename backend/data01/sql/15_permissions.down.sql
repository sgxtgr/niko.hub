BEGIN;
REVOKE SELECT ON audit.aggregated_statistics FROM niko_data01_audit_reader;
REVOKE USAGE ON SCHEMA audit FROM niko_data01_audit_reader;
REVOKE SELECT ON analytics.submission_scores,
    analytics.complete_answers,
    analytics.class_summary,
    analytics.class_literacy,
    analytics.class_topic_statistics,
    analytics.student_progress,
    analytics.question_statistics,
    analytics.test_statistics,
    analytics.mode_comparison FROM niko_data01_analytics_reader;
REVOKE USAGE ON SCHEMA analytics FROM niko_data01_analytics_reader;
COMMIT;
