#!/usr/bin/env bash
# ============================================================================
# run_tests.sh — единая точка запуска тестов NIKO.hub QA Automation.
#
# Ground truth: ТЗ NIKO.hub v1.2.
#
# Почему изоляция обязательна:
#   * rate_limit (NFR-11): тесты Rate Limiting отправляют >30 запросов/мин
#     и получают 429; если запускать их вместе с остальными, соседние тесты
#     попадут под лимит и дадут ложные падения. Поэтому они идут ОТДЕЛЬНЫМ
#     прогоном последними (см. README.md).
#   * flaky: нестабильные тесты изолируются, чтобы не портили общий отчёт;
#     их падение не блокирует основной прогон.
#
# Использование:
#   ./scripts/run_tests.sh           # полный прогон: основные -> flaky -> rate_limit
#   ./scripts/run_tests.sh quick     # только основные тесты (без flaky/rate_limit)
#   ./scripts/run_tests.sh flaky     # только нестабильные тесты
#   ./scripts/run_tests.sh rate      # только Rate Limiting (изолированно)
# ============================================================================
set -euo pipefail

cd "$(dirname "$0")/.."
mkdir -p reports

MODE="${1:-full}"

run_main() {
    echo "=== [1/3] Основной прогон (без flaky, без rate_limit) ==="
    pytest -m "not flaky and not rate_limit" \
        --html=reports/report.html \
        --self-contained-html \
        -p no:cacheprovider
}

run_flaky() {
    echo "=== [2/3] Flaky-тесты (отдельный прогон) ==="
    pytest -m "flaky" \
        --html=reports/report_flaky.html \
        --self-contained-html \
        -p no:cacheprovider
}

run_rate_limit() {
    echo "=== [3/3] Rate Limiting (NFR-11) — строго изолированный прогон ==="
    pytest -m "rate_limit" \
        --html=reports/report_rate_limit.html \
        --self-contained-html \
        -p no:cacheprovider
}

case "$MODE" in
    full)
        run_main
        # Flaky и rate_limit не должны ронять весь скрипт:
        # собираем их статусы отдельно.
        FLAKY_RC=0; run_flaky || FLAKY_RC=$?
        RATE_RC=0;  run_rate_limit || RATE_RC=$?
        echo "---"
        echo "Основной прогон: OK (завершён со статусом 0 выше)"
        echo "Flaky:           exit $FLAKY_RC (ожидаемо может падать)"
        echo "Rate limit:      exit $RATE_RC"
        exit 0
        ;;
    quick)
        run_main
        ;;
    flaky)
        run_flaky
        ;;
    rate)
        run_rate_limit
        ;;
    *)
        echo "Неизвестный режим: $MODE" >&2
        echo "Допустимо: full | quick | flaky | rate" >&2
        exit 2
        ;;
esac
