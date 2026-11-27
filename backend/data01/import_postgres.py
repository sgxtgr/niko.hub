"""Transactional COPY loader for a fresh, isolated NIKO.hub database."""
import argparse
import csv
import io
import json
import os
from pathlib import Path

from export_postgres import TABLE_COLUMNS


def load_csv(folder):
    tables = {}
    for table, columns in TABLE_COLUMNS.items():
        with (folder / f"{table}.csv").open(encoding="utf-8", newline="") as stream:
            reader = csv.DictReader(stream)
            if reader.fieldnames != columns:
                raise ValueError(f"Unexpected CSV header: {table}")
            rows = list(reader)
            if any(None in row or None in row.values() for row in rows):
                raise ValueError(f"Malformed CSV: {table}")
            tables[table] = rows
    return tables


def upload_manifests(folder, versions):
    from minio import Minio
    endpoint = os.environ["MINIO_ENDPOINT"]
    bucket = os.environ.get("MINIO_BUCKET", "synthetic-kim")
    client = Minio(endpoint, access_key=os.environ["MINIO_ACCESS_KEY"],
                   secret_key=os.environ["MINIO_SECRET_KEY"],
                   secure=os.environ.get("MINIO_SECURE", "false").lower() == "true")
    if client.get_bucket_versioning(bucket).status != "Enabled":
        raise ValueError("MinIO bucket must already have versioning enabled")
    for row in versions:
        if row["bucket"] != bucket:
            raise ValueError("Fixture bucket differs from configured bucket")
        filename = f'{row["test_id"]}.json'
        if row["object_key"] != f"data01/{filename}":
            raise ValueError("Unexpected object key")
        payload = (folder / "manifests" / filename).read_bytes()
        if not 0 < len(payload) <= 2_000_000:
            raise ValueError("Invalid manifest size")
        doc = json.loads(payload)
        if doc["id"] != row["test_id"] or doc["versionId"] != row["id"]:
            raise ValueError("Manifest identity mismatch")
        result = client.put_object(bucket, row["object_key"], io.BytesIO(payload),
                                   len(payload), content_type="application/json")
        if not result.version_id or result.version_id == "null":
            raise ValueError("MinIO did not return an immutable version ID")
        row.update(object_version_id=result.version_id, size_bytes=str(len(payload)))


def import_fixture(folder, database_url, *, allow_demo=False, upload_kim=False):
    import psycopg
    from psycopg import sql
    tables = load_csv(folder)
    active = any(r["is_active"].lower() in ("true", "t", "1") for r in tables["users"])
    if active and not (allow_demo and upload_kim):
        raise ValueError("Active demo accounts require --allow-demo and --upload-kim on an isolated stand")
    counts = {}
    with psycopg.connect(database_url) as conn:
        with conn.cursor() as cur:
            # Refuse nonempty targets rather than overwrite existing accounts or tests.
            for table in TABLE_COLUMNS:
                ident = sql.Identifier("public", table)
                cur.execute(sql.SQL("LOCK TABLE {} IN SHARE ROW EXCLUSIVE MODE").format(ident))
                cur.execute(sql.SQL("SELECT EXISTS (SELECT 1 FROM {})").format(ident))
                if cur.fetchone()[0]:
                    raise ValueError(f"Target table is not empty: {table}")
            if upload_kim:
                upload_manifests(folder, tables["test_versions"])
            for table, columns in TABLE_COLUMNS.items():
                query = sql.SQL("COPY {} ({}) FROM STDIN").format(
                    sql.Identifier("public", table), sql.SQL(", ").join(map(sql.Identifier, columns)))
                with cur.copy(query) as copy:
                    for row in tables[table]:
                        # pandas writes SQL NULL as empty fields in these fixtures.
                        copy.write_row([None if row[c] == "" and c in {"current_version_id", "deadline_at", "closed_at", "auto_score"} else row[c] for c in columns])
                counts[table] = len(tables[table])
            cur.execute("""UPDATE public.tests t SET current_version_id = (
                SELECT id FROM public.test_versions tv WHERE tv.test_id = t.id
                ORDER BY version_number DESC LIMIT 1)""")
            cur.execute("SELECT count(*) FROM public.tests WHERE current_version_id IS NULL")
            if cur.fetchone()[0]:
                raise ValueError("A test has no version")
    return counts


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--input", type=Path, default=Path("output_pg"))
    parser.add_argument("--allow-demo", action="store_true")
    parser.add_argument("--upload-kim", action="store_true")
    args = parser.parse_args()
    if not os.environ.get("DATABASE_URL"):
        parser.error("DATABASE_URL is required")
    counts = import_fixture(args.input, os.environ["DATABASE_URL"],
                            allow_demo=args.allow_demo, upload_kim=args.upload_kim)
    for table, count in counts.items():
        print(f"{table}: {count}")
    print("Import committed")


if __name__ == "__main__":
    main()
