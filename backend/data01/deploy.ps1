param(
 [ValidateSet('niko_data01_medium','niko_data01_test','niko_data01_large')][string]$Database='niko_data01_medium',
 [string]$Dataset='output_pg_medium',
 [string]$Psql='C:\Program Files\PostgreSQL\17\bin\psql.exe',
 [string]$Migration='',
 [switch]$Fresh
)
$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
$root=$PSScriptRoot
$data=(Resolve-Path $Dataset).Path
$log=Join-Path $root "benchmark_$Database.txt"
function Run-Sql([string]$File) {
 & $Psql -X -U postgres -h localhost -d $Database -v ON_ERROR_STOP=1 -f $File
 if ($LASTEXITCODE -ne 0) { throw "SQL failed: $File" }
}
function Query([string]$Sql) {
 $result=& $Psql -X -U postgres -h localhost -d $Database -v ON_ERROR_STOP=1 -At -c $Sql
 if ($LASTEXITCODE -ne 0) { throw 'Query failed' }
 return $result
}
Start-Transcript -Path $log -Force
try {
 if ($Fresh) {
  if ((Query "SELECT count(*) FROM pg_tables WHERE schemaname NOT IN ('pg_catalog','information_schema')") -ne '0') { throw 'Fresh requires an empty database' }
  $migrationPath=(Resolve-Path $Migration).Path
  Run-Sql $migrationPath
  Push-Location $data
  try {
   & $Psql -X -U postgres -h localhost -d $Database -v ON_ERROR_STOP=1 --single-transaction -f (Join-Path $root 'sql/import_fixture.sql')
   if ($LASTEXITCODE -ne 0) { throw 'Import failed' }
  } finally { Pop-Location }
 }
 if ((Query "SELECT count(*) FROM pg_namespace WHERE nspname IN ('analytics','audit')") -ne '0') { throw 'Analytics or audit schema already exists; refusing to overwrite' }
 Run-Sql (Join-Path $root 'sql/01_analytics_catalog.up.sql')
 Push-Location $data
 try {
  Query "\copy analytics.question_catalog FROM 'question_catalog.csv' WITH (FORMAT CSV, HEADER TRUE, ENCODING 'UTF8')"
 } finally { Pop-Location }
 foreach ($name in @('02_analytics_views','05_class_views','07_topic_views','09_student_progress','11_test_statistics','13_audit_views','15_permissions')) { Run-Sql (Join-Path $root "sql/$name.up.sql") }
 foreach ($name in @('04_analytics_checks','06_class_checks','08_topic_checks','10_student_progress_checks','12_test_statistics_checks','14_audit_checks','16_permissions_checks','17_edge_case_checks','18_performance_baseline')) { Run-Sql (Join-Path $root "sql/$name.sql") }
 Write-Host '[DATA-01] Deployment, checks and benchmark completed'
} finally { Stop-Transcript }
