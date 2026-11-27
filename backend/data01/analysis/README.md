# Группа C — воспроизводимый анализ

Версия для согласования. Из корня репозитория выполните:

```powershell
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r backend/data01/analysis/requirements.txt
.\.venv\Scripts\python.exe backend/data01/analysis/analyze_group_c.py
```

Скрипт проверяет структуру CSV, создаёт analysis_results.json и четыре рисунка в figures/ (включая график QA по опубликованным агрегатам Аникиной). Seed 20261127; SHA-256 фиксирует байты источника. PDF и Markdown содержат одинаковые текстовые разделы; реестр метрик и ответы защиты подготовлены отдельно.

Отдельный контур DATA-01 (не генератор конкретного CSV): из backend/data01, после установки его собственных зависимостей: `python export_postgres.py --students 100 --teachers 8 --classes 10 --sessions 500 --seed 20261127 --output output_pg`. Импорт `python import_postgres.py --input output_pg` только в пустую изолированную БД с миграциями Core и DATABASE_URL. Для живого demo API см. backend/data01/README.md: `python export_postgres.py --demo --output output_pg_demo`, затем `python import_postgres.py --input output_pg_demo --allow-demo --upload-kim` при настроенном versioned MinIO. Не публиковать демо-учётные записи.

Не подтверждены C-19, первичные QA-логи, реферативный журнал и официальная шкала. Скрипт обновляет только расчётный JSON и рисунки; исходный CSV не изменяется. Единый отчёт находится в docs/reports/report_group_c_analytics_unified.pdf и .md. Исходный отчёт Конкина сохранён на прежнем пути, чтобы не нарушить координаты его ответов.

Редакция 3: PDF содержит 19 физических страниц, 16 страниц основного текста, 7 страниц C-10–C-18. Исходный отчёт Конкина не перезаписывается.
