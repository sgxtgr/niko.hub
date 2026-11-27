"""Standalone, deterministic NIKO.hub synthetic dataset (NOT a production DB schema)."""
from __future__ import annotations

import argparse
from datetime import datetime, timedelta, timezone
from pathlib import Path
import random
import uuid

import pandas as pd
from faker import Faker

AREAS = ("mathematical", "natural_science", "financial")
TOPICS = {
    "mathematical": ("quantities", "data_interpretation", "spatial_reasoning"),
    "natural_science": ("scientific_explanation", "evidence_interpretation", "research_design"),
    "financial": ("budget", "savings", "financial_risks"),
}
MODES = ("training", "simulation")


def _uuid(rng: random.Random) -> str:
    return str(uuid.UUID(int=rng.getrandbits(128), version=4))


def generate(*, students: int = 100, teachers: int = 8, classes: int = 10,
             sessions: int = 500, seed: int = 42,
             reference_date: str = "2026-11-20") -> dict[str, pd.DataFrame]:
    """Generate coherent fictional users, classrooms, sessions and question outcomes.

    timestamps are UTC; each attempt is worth 0 or 1 point; session totals are derived
    from attempts. Values/codes are *temporary* and must be mapped to the Core DB schema.
    """
    if min(students, teachers, classes) < 1 or sessions < 0:
        raise ValueError("students, teachers, classes must be positive; sessions >= 0")
    if classes > students:
        raise ValueError("every virtual class needs at least one student")
    if not isinstance(seed, int):
        raise ValueError("seed must be an integer")
    try:
        anchor = datetime.strptime(reference_date, "%Y-%m-%d").replace(tzinfo=timezone.utc)
    except (ValueError, TypeError) as exc:
        raise ValueError("reference_date must be a real YYYY-MM-DD date") from exc

    rng = random.Random(seed)
    faker = Faker("ru_RU")
    faker.seed_instance(seed)
    profiles: list[dict] = []
    classroom: list[dict] = []
    results: list[dict] = []
    attempts: list[dict] = []

    teacher_ids = []
    for _ in range(teachers):
        uid = _uuid(rng)
        teacher_ids.append(uid)
        profiles.append(dict(profile_id=uid, role="teacher", display_name=faker.name(),
                             grade=None, class_id=None))

    class_ids = []
    for i in range(classes):
        cid = _uuid(rng)
        class_ids.append(cid)
        grade = 6 + (i % 5)
        classroom.append(dict(class_id=cid, teacher_id=rng.choice(teacher_ids),
                              grade=grade, label=f"{grade}-{i+1:02d}"))

    grade_map = {c["class_id"]: c["grade"] for c in classroom}
    assignments = class_ids + [rng.choice(class_ids) for _ in range(students - classes)]
    rng.shuffle(assignments)
    student_ids = []
    for cid in assignments:
        uid = _uuid(rng)
        student_ids.append(uid)
        profiles.append(dict(profile_id=uid, role="student", display_name=faker.name(),
                             grade=grade_map[cid], class_id=cid))

    # Stable per-user/per-topic propensities; not an empirically calibrated learning model.
    skills = {sid: {topic: rng.uniform(.25, .88)
                    for topics in TOPICS.values() for topic in topics}
              for sid in student_ids}
    for _ in range(sessions):
        sid = rng.choice(student_ids)
        area = rng.choice(AREAS)
        mode = rng.choice(MODES)
        count = rng.choice((10, 12, 15))  # illustrative question count, not a KIM contract
        finished = anchor - timedelta(minutes=rng.randint(60, 90 * 24 * 60))
        duration = rng.randint(12, 45) if mode == "training" else rng.randint(35, 90)
        started = finished - timedelta(minutes=duration)
        session_id = _uuid(rng)
        earned = 0
        for number in range(1, count + 1):
            topic = TOPICS[area][(number - 1) % len(TOPICS[area])]  # fixed for one KIM version
            p = max(.03, min(.97, skills[sid][topic] + rng.gauss(0, .06)))
            awarded = int(rng.random() < p)
            earned += awarded
            attempts.append(dict(attempt_id=_uuid(rng), session_id=session_id,
                                 question_number=number, literacy_area=area,
                                 topic=topic, earned_points=awarded, max_points=1))
        results.append(dict(session_id=session_id, student_id=sid,
                            literacy_area=area, mode=mode,
                            started_at=started.isoformat(), completed_at=finished.isoformat(),
                            points=earned, max_points=count,
                            score_percent=round(100 * earned / count, 2)))

    return {
        "profiles": pd.DataFrame(profiles, columns=["profile_id", "role", "display_name", "grade", "class_id"]),
        "classes": pd.DataFrame(classroom, columns=["class_id", "teacher_id", "grade", "label"]),
        "sessions": pd.DataFrame(results, columns=["session_id", "student_id", "literacy_area", "mode", "started_at", "completed_at", "points", "max_points", "score_percent"]),
        "attempts": pd.DataFrame(attempts, columns=["attempt_id", "session_id", "question_number", "literacy_area", "topic", "earned_points", "max_points"]),
    }


def main() -> None:
    parser = argparse.ArgumentParser(description="Generate local fictional NIKO.hub data; no DB writes")
    parser.add_argument("--students", type=int, default=100)
    parser.add_argument("--teachers", type=int, default=8)
    parser.add_argument("--classes", type=int, default=10)
    parser.add_argument("--sessions", type=int, default=500)
    parser.add_argument("--seed", type=int, default=42)
    parser.add_argument("--reference-date", default="2026-11-20")
    parser.add_argument("--output", type=Path, default=Path("output"))
    args = parser.parse_args()
    data = generate(students=args.students, teachers=args.teachers, classes=args.classes,
                    sessions=args.sessions, seed=args.seed, reference_date=args.reference_date)
    args.output.mkdir(parents=True, exist_ok=True)
    for key, frame in data.items():
        destination = args.output / f"{key}.csv"
        frame.to_csv(destination, index=False, encoding="utf-8")
        print(f"{destination}: {len(frame)} rows")

if __name__ == "__main__":
    main()
