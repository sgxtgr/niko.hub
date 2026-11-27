# DATA-01 benchmark

PostgreSQL 17.12, Windows. Five measured runs per view after one warm-up; EXPLAIN ANALYZE, BUFFERS. 50 measurements per dataset.

| Dataset | Students | Submissions | Answers | Database size |
|---|---:|---:|---:|---:|
| Baseline | 100 | 500 | 6151 | 10086 kB |
| Medium | 1000 | 5000 | 61680 | 19 MB |

Settings: shared_buffers=128MB, work_mem=4MB, effective_cache_size=4GB, max_parallel_workers_per_gather=2.

| View | Baseline median ms | Medium median ms | Medium max ms | Ratio |
|---|---:|---:|---:|---:|
| analytics.question_statistics | 33.860 | 775.127 | 786.216 | 22.89x |
| analytics.class_topic_statistics | 27.721 | 629.933 | 832.023 | 22.72x |
| analytics.class_literacy | 29.408 | 517.688 | 541.248 | 17.60x |
| analytics.student_progress | 15.475 | 240.593 | 243.772 | 15.55x |
| analytics.test_statistics | 13.539 | 238.855 | 243.986 | 17.64x |
| analytics.mode_comparison | 11.636 | 238.824 | 251.939 | 20.52x |
| analytics.complete_answers | 21.406 | 172.452 | 192.485 | 8.06x |
| analytics.class_summary | 12.306 | 110.999 | 119.184 | 9.02x |
| analytics.submission_scores | 12.595 | 104.012 | 115.509 | 8.26x |
| audit.aggregated_statistics | 0.635 | 14.211 | 14.573 | 22.38x |

## Findings

All measured Medium executions completed in under one second (maximum 832.023 ms). Scaling is nonlinear. Temporary block reads/writes were observed for class_literacy (3045/3050), class_topic_statistics (3630/3635) and question_statistics (4440/4450), indicating temporary I/O and possible memory pressure. No shared block reads were reported during measured runs. These are warm-cache SQL measurements, not API latency, cold-cache or concurrency tests. No production SLA is established. Review execution plans and memory/index options before production scaling; no tuning is claimed in this delivery.

## Reproduction

From backend/data01, against an already deployed test database:

```powershell
$psql = "C:\Program Files\PostgreSQL\17\bin\psql.exe"
& $psql -U postgres -h localhost -d niko_data01_medium -X -P pager=off -v ON_ERROR_STOP=1 -f ".\sql\18_performance_baseline.sql" -o ".\benchmark_medium_results.txt"
```

Use niko_data01_test for Baseline. Keep raw local logs out of Git.
