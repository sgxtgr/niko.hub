BEGIN;
CREATE SCHEMA audit;
REVOKE ALL ON SCHEMA audit FROM PUBLIC;
-- Preserve the ARCH-01 contract; do not expose additional dimensions.
CREATE VIEW audit.aggregated_statistics AS
SELECT mode, submission_count, student_count
FROM public.audit_test_summary
WHERE student_count >= 5;
REVOKE ALL ON audit.aggregated_statistics FROM PUBLIC;
COMMIT;
