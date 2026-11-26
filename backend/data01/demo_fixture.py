"""Opt-in demonstration data; never use these credentials in production."""
import json
from datetime import timedelta


def add_demo(seed, anchor, users, classes, memberships, tests, versions,
             sessions, submissions, answers, catalog, manifests):
    from export_postgres import _id, _utc

    # Verified bcrypt cost-12 fixture hash for password123 (not a production secret).
    password_hash = "$2b$12$PJ62kiGv3RhlkBFpmCRIEexNn70w62G7DSWRsN7mbNga7Fbf2wKFy"
    first = classes[0]
    student_id = next(m["student_id"] for m in memberships if m["class_id"] == first["id"])
    teacher_id = first["teacher_id"]
    admin_id = next(u["id"] for u in users if u["role"] == "admin")
    demo_ids = {student_id: "student", teacher_id: "teacher", admin_id: "admin"}
    for user in users:
        if user["id"] in demo_ids:
            role = demo_ids[user["id"]]
            user.update(email=f"{role}@niko.local", password_hash=password_hash,
                        is_active=True, display_name=f"Демо {role}")

    # Separate version: historical short answers remain consistent with their KIM.
    test_id = _id(seed, "demo-test")
    version_id = _id(seed, "demo-version")
    session_id = _id(seed, "demo-session")
    submission_id = _id(seed, "demo-submission")
    created = _utc(anchor - timedelta(days=2))
    started = _utc(anchor - timedelta(days=1, minutes=20))
    finished = _utc(anchor - timedelta(days=1))
    question = {"id": "q001", "type": "extended", "topic": "budget",
                "prompt": "Объясните, зачем семье планировать бюджет.", "maxScore": 2,
                "criteria": [{"id": "c1", "label": "Указана цель планирования", "maxScore": 1},
                             {"id": "c2", "label": "Приведён пример расходов", "maxScore": 1}]}
    title = "Демонстрационная работа FR-10"
    manifest = {"id": test_id, "versionId": version_id, "title": title,
                "questions": [question], "assets": []}
    payload = (json.dumps(manifest, ensure_ascii=False, indent=2) + "\n").encode("utf-8")
    filename = f"{test_id}.json"
    manifests[filename] = payload
    tests.append(dict(id=test_id, current_version_id=None, created_at=created))
    versions.append(dict(id=version_id, test_id=test_id, version_number=1, title=title,
                         bucket="synthetic-kim", object_key=f"data01/{filename}",
                         object_version_id=f"synthetic-{version_id}", size_bytes=len(payload),
                         duration_seconds=5400, created_by=admin_id, created_at=created))
    sessions.append(dict(id=session_id, student_id=student_id, test_id=test_id,
                         test_version_id=version_id, mode="practice", status="submitted",
                         started_at=started, deadline_at=None, closed_at=finished))
    submissions.append(dict(id=submission_id, session_id=session_id, submitted_at=finished))
    answers.append(dict(submission_id=submission_id, question_id="q001",
                        value="Бюджет помогает планировать расходы, например оплату продуктов.",
                        answer_type="extended", auto_score=None))
    catalog.append(dict(test_version_id=version_id, question_id="q001",
                        literacy_area="financial", topic="budget", max_score=2))
