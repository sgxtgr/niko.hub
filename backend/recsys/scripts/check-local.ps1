param([string]$Database = 'niko_data01_demo', [string]$Catalog = '../data01/output_pg_import_test/question_catalog.csv')
$env:PGCLIENTENCODING = "UTF8"
$ErrorActionPreference = 'Stop'
Set-Location (Join-Path $PSScriptRoot '..')
if ($Database -ne 'niko_data01_demo') { throw 'Only the isolated demo database is supported by this script.' }
$psql = 'C:\Program Files\PostgreSQL\17\bin\psql.exe'
if (!(Test-Path $psql)) { throw 'psql.exe not found' }
$catalogPath = (Resolve-Path $Catalog).Path.Replace('\','/')
if ($catalogPath.Contains("'")) { throw 'Unsupported catalog path' }
$cred = Get-Credential -UserName postgres -Message 'Local demo PostgreSQL credentials'
$env:PGPASSWORD = $cred.GetNetworkCredential().Password
function Sql([string]$query) {
    & $psql -X -h localhost -U $cred.UserName -d $Database -v ON_ERROR_STOP=1 -At -c $query
    if ($LASTEXITCODE -ne 0) { throw 'SQL failed' }
}
function Apply([string]$file) {
    & $psql -X -h localhost -U $cred.UserName -d $Database -v ON_ERROR_STOP=1 -f $file
    if ($LASTEXITCODE -ne 0) { throw "Migration failed: $file" }
}
try {
    if ((Sql "SELECT to_regclass('analytics.question_catalog') IS NOT NULL") -eq 'f') { Apply '../data01/sql/01_analytics_catalog.up.sql' }
    # Validate all imported version IDs and all existing answers before inserting metadata.
    $tmp = [IO.Path]::GetTempFileName()
    try {
        @"
BEGIN;
CREATE TEMP TABLE incoming (LIKE analytics.question_catalog INCLUDING ALL);
\copy incoming FROM '$catalogPath' WITH (FORMAT csv, HEADER true)
DO `$`$ BEGIN
IF NOT EXISTS (SELECT 1 FROM incoming) OR EXISTS (SELECT 1 FROM incoming i LEFT JOIN public.test_versions v ON v.id=i.test_version_id WHERE v.id IS NULL) OR EXISTS (SELECT 1 FROM public.submission_answers a JOIN public.submissions s ON s.id=a.submission_id JOIN public.test_sessions t ON t.id=s.session_id LEFT JOIN incoming i ON i.test_version_id=t.test_version_id AND i.question_id=a.question_id WHERE i.question_id IS NULL) THEN RAISE EXCEPTION 'Catalog does not match demo database'; END IF;
IF EXISTS (SELECT 1 FROM incoming i JOIN analytics.question_catalog q USING(test_version_id,question_id) WHERE (i.literacy_area,i.topic,i.max_score) IS DISTINCT FROM (q.literacy_area,q.topic,q.max_score)) THEN RAISE EXCEPTION 'Existing catalog conflicts'; END IF;
END `$`$;
INSERT INTO analytics.question_catalog SELECT * FROM incoming ON CONFLICT DO NOTHING;
COMMIT;
"@ | ForEach-Object { [IO.File]::WriteAllText($tmp, $_, [Text.UTF8Encoding]::new($false)) }
        Apply $tmp
    } finally { Remove-Item $tmp -ErrorAction SilentlyContinue }
    foreach ($pair in @(@('analytics.submission_scores','02_analytics_views'),@('analytics.class_summary','05_class_views'),@('analytics.class_topic_statistics','07_topic_views'))) {
        if ((Sql "SELECT to_regclass('$($pair[0])') IS NOT NULL") -eq 'f') { Apply "../data01/sql/$($pair[1]).up.sql" }
    }
    if ((Sql "SELECT to_regclass('recsys.candidates') IS NOT NULL") -eq 'f') { Apply 'migrations/000001_recsys.up.sql' }
    $user = [uri]::EscapeDataString($cred.UserName)
    $password = [uri]::EscapeDataString($env:PGPASSWORD)
    $env:RECSYS_TEST_DATABASE_URL = "postgres://${user}:${password}@localhost:5432/${Database}?sslmode=disable"
    go mod tidy; if ($LASTEXITCODE) { throw 'go mod tidy failed' }
    go vet ./...; if ($LASTEXITCODE) { throw 'go vet failed' }
    go test ./... -v -count=1; if ($LASTEXITCODE) { throw 'go test failed' }
    go build ./...; if ($LASTEXITCODE) { throw 'go build failed' }
    Write-Host 'Local checks passed (Kafka/MinIO not tested by this script).'
} finally { Remove-Item Env:PGPASSWORD,Env:RECSYS_TEST_DATABASE_URL -ErrorAction SilentlyContinue }
