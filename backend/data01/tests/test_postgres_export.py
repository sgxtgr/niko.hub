"""No PostgreSQL required: check generated fixtures against ARCH-01 invariants."""
from __future__ import annotations

from datetime import datetime
import json
from pathlib import Path
import sys
import tempfile
import unittest
import uuid

import pandas as pd

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from generate import generate, TOPICS
from export_postgres import TABLE_COLUMNS, build_export, save_export


class ExportTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.seed = 87
        cls.original = generate(students=35, teachers=4, classes=6,
                                sessions=140, seed=cls.seed)
        cls.tables, cls.manifests, cls.catalog = build_export(
            cls.original, seed=cls.seed, reference_date="2026-11-20")

    def test_exact_columns_and_counts(self):
        for name, fields in TABLE_COLUMNS.items():
            self.assertEqual(list(self.tables[name].columns), fields)
        self.assertEqual(len(self.tables["users"]), 35 + 4 + 1)
        self.assertEqual(len(self.tables["classes"]), 6)
        self.assertEqual(len(self.tables["class_memberships"]), 35)
        self.assertEqual(len(self.tables["test_sessions"]), 140)
        self.assertEqual(len(self.tables["submissions"]), 140)
        self.assertEqual(len(self.tables["submission_answers"]), len(self.original["attempts"]))

    def test_valid_uuid_and_unique_keys(self):
        for name in ("users", "classes", "tests", "test_versions", "test_sessions", "submissions"):
            values = self.tables[name].id
            self.assertTrue(values.is_unique, name)
            for item in values:
                self.assertEqual(str(uuid.UUID(item)), item)
        self.assertFalse(self.tables["class_memberships"].duplicated(["class_id", "student_id"]).any())
        self.assertFalse(self.tables["submission_answers"].duplicated(["submission_id", "question_id"]).any())

    def test_user_and_class_constraints(self):
        users, classes, memberships = (self.tables[k] for k in ("users", "classes", "class_memberships"))
        self.assertTrue(users.email.str.lower().is_unique)
        self.assertTrue(users.role.isin(["student", "teacher", "admin"]).all())
        self.assertTrue((users.is_active == False).all())  # noqa: E712
        self.assertTrue(users.email.str.endswith("@niko.invalid").all())
        self.assertEqual(users.query("role == 'admin'").shape[0], 1)
        self.assertTrue(classes.invite_code.str.fullmatch(r"[A-Z0-9]{8,32}").all())
        self.assertTrue(classes.invite_code.is_unique)
        self.assertTrue(set(classes.teacher_id) <= set(users.query("role == 'teacher'").id))
        self.assertTrue(set(memberships.class_id) <= set(classes.id))
        self.assertTrue(set(memberships.student_id) <= set(users.query("role == 'student'").id))

    def test_version_foreign_keys_and_catalog(self):
        tests, versions, sessions = (self.tables[k] for k in ("tests", "test_versions", "test_sessions"))
        self.assertTrue(tests.current_version_id.isna().all())  # populated after importing versions
        self.assertTrue(set(versions.test_id) <= set(tests.id))
        self.assertTrue(set(versions.created_by) <= set(self.tables["users"].query("role == 'admin'").id))
        self.assertTrue(set(zip(sessions.test_id, sessions.test_version_id)) <=
                        set(zip(versions.test_id, versions.id)))
        self.assertEqual(len(self.manifests), len(versions))
        for v in versions.itertuples(index=False):
            contents = self.manifests[v.object_key.rsplit("/", 1)[-1]]
            self.assertEqual(len(contents), v.size_bytes)
            m = json.loads(contents)
            self.assertEqual(m["id"], v.test_id)
            self.assertEqual(m["versionId"], v.id)
            self.assertTrue(all(q["type"] == "short" and q["maxScore"] == 1 for q in m["questions"]))
            index = self.catalog[self.catalog.test_version_id == v.id]
            self.assertEqual(len(index), len(m["questions"]))
            for q, cat in zip(m["questions"], index.itertuples(index=False)):
                self.assertEqual(q["id"], cat.question_id)
                self.assertEqual(q["topic"], cat.topic)

    def test_session_checks_and_submission_relationship(self):
        s, su, u = (self.tables[k] for k in ("test_sessions", "submissions", "users"))
        self.assertTrue(s["mode"].isin(["practice", "simulation"]).all())
        self.assertTrue((s.status == "submitted").all())
        self.assertTrue(set(s.student_id) <= set(u.query("role == 'student'").id))
        self.assertTrue((s.deadline_at.notna() == s["mode"].eq("simulation")).all())
        self.assertTrue(s.closed_at.notna().all())
        self.assertTrue(set(su.session_id) == set(s.id))
        self.assertTrue(su.session_id.is_unique)
        for r in s.itertuples(index=False):
            a, closed = datetime.fromisoformat(r.started_at), datetime.fromisoformat(r.closed_at)
            self.assertLess(a, closed)
            if r.mode == "simulation":
                self.assertLess(a, datetime.fromisoformat(r.deadline_at))
                self.assertLessEqual(closed, datetime.fromisoformat(r.deadline_at))
        submitted = su.set_index("session_id").submitted_at
        self.assertTrue(all(row.closed_at == submitted.loc[row.id] for row in s.itertuples(index=False)))

    def test_attempt_scores_and_question_membership(self):
        ans, subs, sessions = (self.tables[k] for k in ("submission_answers", "submissions", "test_sessions"))
        self.assertTrue((ans.answer_type == "short").all())
        self.assertTrue(ans.auto_score.isin([0, 1]).all())
        self.assertTrue(set(ans.submission_id) <= set(subs.id))
        metadata = self.catalog.groupby("test_version_id").question_id.apply(set).to_dict()
        submission_session = subs.set_index("id").session_id
        session_version = sessions.set_index("id").test_version_id
        for row in ans.itertuples(index=False):
            version = session_version.loc[submission_session.loc[row.submission_id]]
            self.assertIn(row.question_id, metadata[version])
        earned = ans.groupby("submission_id").auto_score.sum()
        sub_by_session = subs.set_index("session_id").id
        for row in self.original["sessions"].itertuples(index=False):
            self.assertEqual(int(earned.loc[sub_by_session.loc[row.session_id]]), row.points)

    def test_repeatability_and_seed(self):
        b, mf, md = build_export(self.original, seed=self.seed, reference_date="2026-11-20")
        for name in TABLE_COLUMNS:
            pd.testing.assert_frame_equal(self.tables[name], b[name])
        pd.testing.assert_frame_equal(self.catalog, md)
        self.assertEqual(self.manifests, mf)
        other = generate(students=35, teachers=4, classes=6, sessions=140, seed=88)
        c, _, _ = build_export(other, seed=88, reference_date="2026-11-20")
        self.assertNotEqual(self.tables["test_sessions"].iloc[0].id, c["test_sessions"].iloc[0].id)

    def test_empty_sessions_and_csv_headers(self):
        legacy = generate(students=1, teachers=1, classes=1, sessions=0)
        tables, manifests, catalog = build_export(legacy, seed=42, reference_date="2026-11-20")
        self.assertEqual(len(tables["test_sessions"]), 0)
        self.assertEqual(len(tables["tests"]), 0)
        self.assertFalse(manifests)
        self.assertEqual(len(catalog), 0)
        with tempfile.TemporaryDirectory() as td:
            save_export(tables, manifests, catalog, Path(td))
            for name in TABLE_COLUMNS:
                reloaded = pd.read_csv(Path(td) / f"{name}.csv")
                self.assertEqual(list(reloaded.columns), TABLE_COLUMNS[name])


if __name__ == "__main__":
    unittest.main()
