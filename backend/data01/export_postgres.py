"""Produce CSV tables compatible with ARCH-01 migration 000001 for a disposable DB.

This is a *fixture export*, not a migration, MinIO uploader, or production importer.
It preserves the legacy standalone CSV format in generate.py.
"""
from __future__ import annotations

import argparse
from datetime import datetime, timedelta, timezone
import json
from pathlib import Path
import uuid

import pandas as pd

from generate import AREAS, TOPICS, generate

# Must match 000001_initial_schema.up.sql exactly for the emitted columns.
TABLE_COLUMNS = {
    "users": ["id", "email", "password_hash", "display_name", "role", "is_active", "created_at"],
    "classes": ["id", "teacher_id", "name", "invite_code", "created_at"],
    "class_memberships": ["class_id", "student_id", "joined_at"],
    "tests": ["id", "current_version_id", "created_at"],
    "test_versions": ["id", "test_id", "version_number", "title", "bucket", "object_key",
                      "object_version_id", "size_bytes", "duration_seconds", "created_by", "created_at"],
    "test_sessions": ["id", "student_id", "test_id", "test_version_id", "mode", "status",
                      "started_at", "deadline_at", "closed_at"],
    "submissions": ["id", "session_id", "submitted_at"],
    "submission_answers": ["submission_id", "question_id", "value", "answer_type", "auto_score"],
}

# Placeholder manifest index is NOT a PostgreSQL table in ARCH-01.
CATALOG_COLUMNS = ["test_version_id", "question_id", "literacy_area", "topic", "max_score"]

_NAMESPACE = uuid.UUID("4e92d5b1-2026-45a0-94d4-845d32d12340")


def _id(seed: int, scope: str) -> str:
    return str(uuid.uuid5(_NAMESPACE, f"niko-data01:{seed}:{scope}"))


def _utc(dt: datetime) -> str:
    return dt.isoformat()


def _manifest(area: str, count: int, test_id: str, version_id: str) -> dict:
    return {
        "id": test_id,
        "versionId": version_id,
        "title": f"Synthetic {area} — {count} questions",
        "questions": [
            {"id": f"q{num:03d}", "type": "short", "prompt": f"Synthetic sample question {num}",
             "topic": TOPICS[area][(num - 1) % len(TOPICS[area])], "maxScore": 1}
            for num in range(1, count + 1)
        ],
        "assets": [],
    }


def build_export(legacy: dict[str, pd.DataFrame], *, seed: int, reference_date: str, demo: bool = False
                 ) -> tuple[dict[str, pd.DataFrame], dict[str, bytes], pd.DataFrame]:
    """Transform one deterministic legacy dataset into normalized DB fixture CSVs.

    Returns (table frames, synthetic KIM manifests, non-DB question metadata index).
    `tests.current_version_id` is deliberately NULL for initial COPY, since its FK
    refers to test_versions. The optional loader fills it after COPYing test_versions.
    """
    anchor = datetime.strptime(reference_date, "%Y-%m-%d").replace(tzinfo=timezone.utc)
    created = _utc(anchor - timedelta(days=180))
    joined = _utc(anchor - timedelta(days=179))
    test_created = _utc(anchor - timedelta(days=178))
    users: list[dict] = []
    cls: list[dict] = []
    membership: list[dict] = []
    tests: list[dict] = []
    versions: list[dict] = []
    sess: list[dict] = []
    submissions: list[dict] = []
    answers: list[dict] = []
    catalog: list[dict] = []
    manifests: dict[str, bytes] = {}

    for profile in legacy["profiles"].itertuples(index=False):
        users.append({
            "id": profile.profile_id,
            # Reserved .invalid domain ensures no real mailboxes are used.
            "email": f"{profile.role}-{profile.profile_id}@niko.invalid",
            # A deliberately unusable value, not a password hash for real accounts.
            "password_hash": "!SYNTHETIC_DISABLED_ACCOUNT!",
            "display_name": profile.display_name,
            "role": profile.role,
            "is_active": False,
            "created_at": created,
        })
        if profile.role == "student":
            membership.append({"class_id": profile.class_id,
                               "student_id": profile.profile_id, "joined_at": joined})

    admin_id = _id(seed, "synthetic-admin")
    users.append({"id": admin_id, "email": f"admin-{admin_id}@niko.invalid",
                  "password_hash": "!SYNTHETIC_DISABLED_ACCOUNT!",
                  "display_name": "Synthetic fixture administrator", "role": "admin",
                  "is_active": False, "created_at": created})

    for num, classroom in enumerate(legacy["classes"].itertuples(index=False), 1):
        cls.append({"id": classroom.class_id, "teacher_id": classroom.teacher_id,
                    "name": classroom.label,
                    "invite_code": f"NIKO{num:08d}", "created_at": created})

    # Fixed catalog: one test/version for each distinct (area, number of questions).
    # Critical: question_id -> topic must NOT vary across attempts of one KIM version.
    by_type: dict[tuple[str, int], tuple[str, str]] = {}
    legacy_sessions = legacy["sessions"]
    legacy_attempts = legacy["attempts"]
    counts = legacy_attempts.groupby("session_id").size().to_dict()
    variants = sorted({(row.literacy_area, int(counts[row.session_id]))
                       for row in legacy_sessions.itertuples(index=False)})
    for area, count in variants:
        if area not in AREAS or count <= 0:
            raise ValueError(f"invalid generated test variant: {area}/{count}")
        test_id = _id(seed, f"test:{area}:{count}")
        version_id = _id(seed, f"version:{area}:{count}:1")
        by_type[(area, count)] = test_id, version_id
        manifest = _manifest(area, count, test_id, version_id)
        if demo:
            for question in manifest["questions"]:
                question.update(correctAnswer="1", explanation="Synthetic fixture: expected value is 1.")
        encoded = (json.dumps(manifest, ensure_ascii=False, indent=2) + "\n").encode("utf-8")
        if len(encoded) > 2_000_000:
            raise ValueError("synthetic KIM exceeds 2 MB")
        path = f"{test_id}.json"
        manifests[path] = encoded
        tests.append({"id": test_id, "current_version_id": None, "created_at": test_created})
        versions.append({"id": version_id, "test_id": test_id, "version_number": 1,
                         "title": manifest["title"], "bucket": "synthetic-kim",
                         "object_key": f"data01/{path}",
                         # Placeholder only; a real MinIO upload must supply its own version ID.
                         "object_version_id": f"synthetic-{version_id}",
                         "size_bytes": len(encoded), "duration_seconds": 5400,
                         "created_by": admin_id, "created_at": test_created})
        for question in manifest["questions"]:
            catalog.append({"test_version_id": version_id, "question_id": question["id"],
                            "literacy_area": area, "topic": question["topic"],
                            "max_score": question["maxScore"]})

    answer_by_session = {key: frame for key, frame in legacy_attempts.groupby("session_id", sort=False)}
    for row in legacy_sessions.itertuples(index=False):
        count = int(counts[row.session_id])
        test_id, version_id = by_type[(row.literacy_area, count)]
        submitted_at = row.completed_at
        deadline = None
        if row.mode == "simulation":
            deadline = _utc(datetime.fromisoformat(row.started_at) + timedelta(minutes=90))
        elif row.mode != "training":
            raise ValueError(f"unknown legacy mode: {row.mode}")
        sess.append({"id": row.session_id, "student_id": row.student_id,
                     "test_id": test_id, "test_version_id": version_id,
                     "mode": "practice" if row.mode == "training" else "simulation",
                     "status": "submitted", "started_at": row.started_at,
                     "deadline_at": deadline, "closed_at": submitted_at})
        submission_id = _id(seed, f"submission:{row.session_id}")
        submissions.append({"id": submission_id, "session_id": row.session_id,
                            "submitted_at": submitted_at})
        for attempt in answer_by_session[row.session_id].itertuples(index=False):
            correct_topic = TOPICS[row.literacy_area][(int(attempt.question_number) - 1) % len(TOPICS[row.literacy_area])]
            if attempt.topic != correct_topic:
                raise ValueError("legacy attempt topic does not match fixed version catalog")
            answers.append({"submission_id": submission_id,
                            "question_id": f"q{int(attempt.question_number):03d}",
                            "value": "1" if int(attempt.earned_points) else "0",
                            "answer_type": "short", "auto_score": int(attempt.earned_points)})

    if demo:
        from demo_fixture import add_demo
        add_demo(seed, anchor, users, cls, membership, tests, versions,
                 sess, submissions, answers, catalog, manifests)

    rows = {
        "users": users,
        "classes": cls,
        "class_memberships": membership,
        "tests": tests,
        "test_versions": versions,
        "test_sessions": sess,
        "submissions": submissions,
        "submission_answers": answers,
    }
    frames = {name: pd.DataFrame(rows[name], columns=columns)
              for name, columns in TABLE_COLUMNS.items()}
    if demo:
        frames["submission_answers"]["auto_score"] = frames["submission_answers"]["auto_score"].astype("Int64")
    return frames, manifests, pd.DataFrame(catalog, columns=CATALOG_COLUMNS)


def save_export(frames: dict[str, pd.DataFrame], manifests: dict[str, bytes],
                catalog: pd.DataFrame, output: Path) -> None:
    output.mkdir(parents=True, exist_ok=True)
    for name, frame in frames.items():
        file = output / f"{name}.csv"
        frame.to_csv(file, index=False, encoding="utf-8")
        print(f"{file}: {len(frame)} records")
    extra = output / "question_catalog.csv"
    catalog.to_csv(extra, index=False, encoding="utf-8")
    print(f"{extra}: {len(catalog)} metadata records (NOT a database table)")
    folder = output / "manifests"
    folder.mkdir(exist_ok=True)
    for name, payload in manifests.items():
        (folder / name).write_bytes(payload)
    print(f"{folder}: {len(manifests)} LOCAL synthetic manifests (NOT uploaded to MinIO)")


def main() -> None:
    parser = argparse.ArgumentParser(description="Export NIKO.hub synthetic data as ARCH-01 PostgreSQL fixtures")
    parser.add_argument("--students", type=int, default=100)
    parser.add_argument("--teachers", type=int, default=8)
    parser.add_argument("--classes", type=int, default=10)
    parser.add_argument("--sessions", type=int, default=500)
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument("--reference-date", default="2026-11-20")
    parser.add_argument("--output", type=Path, default=Path("output_pg"))
    parser.add_argument("--demo", action="store_true", help="Enable isolated demo accounts and FR-10 fixture")
    args = parser.parse_args()
    legacy = generate(students=args.students, teachers=args.teachers, classes=args.classes,
                      sessions=args.sessions, seed=args.seed, reference_date=args.reference_date)
    frames, manifests, catalog = build_export(legacy, seed=args.seed, reference_date=args.reference_date, demo=args.demo)
    save_export(frames, manifests, catalog, args.output)


if __name__ == "__main__":
    main()
