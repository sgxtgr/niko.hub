import sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import json
import tempfile
import unittest
from pathlib import Path

from generate import generate
from export_postgres import build_export, save_export
from import_postgres import load_csv


class DemoTests(unittest.TestCase):
    def test_demo_relationships_and_csv(self):
        legacy = generate(students=10, teachers=2, classes=3, sessions=20)
        tables, manifests, catalog = build_export(legacy, seed=42, reference_date="2026-11-20", demo=True)
        active = tables['users'].query('is_active').set_index('role')
        self.assertEqual(set(active.email), {'student@niko.local', 'teacher@niko.local', 'admin@niko.local'})
        first = tables['classes'].iloc[0]
        self.assertEqual(first.teacher_id, active.loc['teacher', 'id'])
        members = tables['class_memberships']
        self.assertTrue(((members.class_id == first.id) & (members.student_id == active.loc['student', 'id'])).any())
        answer = tables['submission_answers'].query("answer_type == 'extended'")
        self.assertEqual(len(answer), 1)
        self.assertTrue(answer.auto_score.isna().all())
        sub = tables['submissions'].set_index('id').loc[answer.iloc[0].submission_id]
        session = tables['test_sessions'].set_index('id').loc[sub.session_id]
        self.assertEqual(session.student_id, active.loc['student', 'id'])
        self.assertEqual(session.status, 'submitted')
        question = json.loads(manifests[f'{session.test_id}.json'])['questions'][0]
        self.assertEqual(question['type'], 'extended')
        self.assertEqual(sum(c['maxScore'] for c in question['criteria']), question['maxScore'])
        self.assertEqual(len(tables['submissions']), 21)
        with tempfile.TemporaryDirectory() as folder:
            save_export(tables, manifests, catalog, Path(folder))
            rows = load_csv(Path(folder))['submission_answers']
            self.assertTrue(all(r['auto_score'] in ('0', '1') for r in rows if r['answer_type'] == 'short'))
            self.assertEqual(next(r for r in rows if r['answer_type'] == 'extended')['auto_score'], '')

    def test_bcrypt(self):
        try:
            import bcrypt
        except ImportError:
            self.skipTest('bcrypt dependency not installed')
        tables, _, _ = build_export(generate(students=1, teachers=1, classes=1, sessions=0), seed=42, reference_date='2026-11-20', demo=True)
        for h in tables['users'].query('is_active').password_hash:
            self.assertTrue(bcrypt.checkpw(b'Password123!', h.encode()))
            self.assertEqual(h.split('$')[2], '12')
