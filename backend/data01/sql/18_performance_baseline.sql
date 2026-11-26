\set ON_ERROR_STOP on
\echo [DATA-01] Stage 5.2.1 performance baseline
BEGIN;
SET LOCAL statement_timeout = '120s';
SET LOCAL lock_timeout = '5s';
SELECT version();
SELECT current_database() AS database_name, pg_size_pretty(pg_database_size(current_database())) AS database_size;
SHOW shared_buffers;
SHOW work_mem;
SHOW effective_cache_size;
SHOW max_parallel_workers_per_gather;
CREATE TEMP TABLE performance_results (
    view_name TEXT NOT NULL,
    run_number INTEGER NOT NULL,
    planning_ms DOUBLE PRECISION,
    execution_ms DOUBLE PRECISION,
    actual_rows BIGINT,
    shared_hit_blocks BIGINT,
    shared_read_blocks BIGINT,
    temp_read_blocks BIGINT,
    temp_written_blocks BIGINT
) ON COMMIT DROP;
DO $$
DECLARE
    v_name TEXT;
    v_run INTEGER;
    query_plan JSONB;
    root_plan JSONB;
    view_names TEXT[] := ARRAY[
        'analytics.submission_scores',
        'analytics.complete_answers',
        'analytics.class_summary',
        'analytics.class_literacy',
        'analytics.class_topic_statistics',
        'analytics.student_progress',
        'analytics.question_statistics',
        'analytics.test_statistics',
        'analytics.mode_comparison',
        'audit.aggregated_statistics'
    ];
BEGIN
    FOREACH v_name IN ARRAY view_names LOOP
        RAISE NOTICE 'Benchmarking %', v_name;
        EXECUTE format('EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) SELECT * FROM %s', v_name) INTO query_plan;
        FOR v_run IN 1..5 LOOP
            EXECUTE format('EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) SELECT * FROM %s', v_name) INTO query_plan;
            root_plan := query_plan -> 0 -> 'Plan';
            INSERT INTO performance_results VALUES (
                v_name, v_run,
                (query_plan -> 0 ->> 'Planning Time')::DOUBLE PRECISION,
                (query_plan -> 0 ->> 'Execution Time')::DOUBLE PRECISION,
                (root_plan ->> 'Actual Rows')::BIGINT,
                COALESCE((root_plan ->> 'Shared Hit Blocks')::BIGINT, 0),
                COALESCE((root_plan ->> 'Shared Read Blocks')::BIGINT, 0),
                COALESCE((root_plan ->> 'Temp Read Blocks')::BIGINT, 0),
                COALESCE((root_plan ->> 'Temp Written Blocks')::BIGINT, 0)
            );
        END LOOP;
    END LOOP;
END;
$$;
SELECT view_name, COUNT(*) AS runs, MAX(actual_rows) AS rows,
    ROUND(MIN(execution_ms)::NUMERIC, 3) AS min_ms,
    ROUND(AVG(execution_ms)::NUMERIC, 3) AS avg_ms,
    ROUND((percentile_cont(0.5) WITHIN GROUP (ORDER BY execution_ms))::NUMERIC, 3) AS median_ms,
    ROUND(MAX(execution_ms)::NUMERIC, 3) AS max_ms
FROM performance_results GROUP BY view_name ORDER BY median_ms DESC;
SELECT view_name,
    ROUND(AVG(planning_ms)::NUMERIC, 3) AS avg_planning_ms,
    ROUND(AVG(shared_hit_blocks), 1) AS avg_shared_hits,
    ROUND(AVG(shared_read_blocks), 1) AS avg_shared_reads,
    SUM(temp_read_blocks) AS temp_reads,
    SUM(temp_written_blocks) AS temp_writes
FROM performance_results GROUP BY view_name ORDER BY view_name;
SELECT COUNT(*) AS total_measurements FROM performance_results;
ROLLBACK;
\echo [DATA-01] Stage 5.2.1 benchmark completed
