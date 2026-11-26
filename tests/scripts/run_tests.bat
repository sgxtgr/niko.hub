@echo off
REM ============================================================================
REM run_tests.bat - единая точка запуска тестов NIKO.hub QA Automation (Windows).
REM
REM Ground truth: ТЗ NIKO.hub v1.2.
REM
REM Почему изоляция обязательна:
REM   * rate_limit (NFR-11): тесты Rate Limiting отправляют ^>30 запросов/мин
REM     и получают 429; если запускать их вместе с остальными, соседние тесты
REM     попадут под лимит и дадут ложные падения. Поэтому они идут ОТДЕЛЬНЫМ
REM     прогоном последними (см. README.md).
REM   * flaky: нестабильные тесты изолируются, чтобы не портили общий отчёт;
REM     их падение не блокирует основной прогон.
REM
REM Использование:
REM   scripts\run_tests.bat           полный прогон: основные -^> flaky -^> rate_limit
REM   scripts\run_tests.bat quick     только основные тесты (без flaky/rate_limit)
REM   scripts\run_tests.bat flaky     только нестабильные тесты
REM   scripts\run_tests.bat rate      только Rate Limiting (изолированно)
REM ============================================================================
setlocal enabledelayedexpansion

cd /d "%~dp0\.."
if not exist reports mkdir reports

set "MODE=%~1"
if "%MODE%"=="" set "MODE=full"

if /i "%MODE%"=="quick" goto :main
if /i "%MODE%"=="flaky" goto :flaky
if /i "%MODE%"=="rate"  goto :rate
if /i not "%MODE%"=="full" goto :usage

echo === [1/3] Основной прогон (без flaky, без rate_limit) ===
call :run_pytest "not flaky and not rate_limit" report.html
set "MAIN_RC=%ERRORLEVEL%"

echo === [2/3] Flaky-тесты (отдельный прогон) ===
call :run_pytest "flaky" report_flaky.html
set "FLAKY_RC=%ERRORLEVEL%"

echo === [3/3] Rate Limiting (NFR-11) - строго изолированный прогон ===
call :run_pytest "rate_limit" report_rate_limit.html
set "RATE_RC=%ERRORLEVEL%"

echo ---
echo Основной прогон: exit %MAIN_RC%
echo Flaky:           exit %FLAKY_RC% (ожидаемо может падать)
echo Rate limit:      exit %RATE_RC%
REM Полный прогон всегда завершается 0: flaky и rate_limit не блокируют пайплайн.
exit /b 0

:main
call :run_pytest "not flaky and not rate_limit" report.html
exit /b %ERRORLEVEL%

:flaky
call :run_pytest "flaky" report_flaky.html
exit /b %ERRORLEVEL%

:rate
call :run_pytest "rate_limit" report_rate_limit.html
exit /b %ERRORLEVEL%

:usage
echo Неизвестный режим: %MODE% 1>&2
echo Допустимо: full ^| quick ^| flaky ^| rate 1>&2
exit /b 2

REM ---------------------------------------------------------------------------
REM :run_pytest ^<выражение маркеров^> ^<имя отчёта^>
REM ---------------------------------------------------------------------------
:run_pytest
pytest -m "%~1" --html=reports\%~2 --self-contained-html -p no:cacheprovider
exit /b %ERRORLEVEL%
