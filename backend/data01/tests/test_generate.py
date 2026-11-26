"""Contract-neutral tests; run with python -m unittest discover -s tests -v."""
import sys
from pathlib import Path
import unittest

import pandas as pd
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from generate import AREAS, MODES, TOPICS, generate


class GeneratorTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.d = generate(students=45, teachers=4, classes=7, sessions=180, seed=19)

    def test_row_counts_and_unique_ids(self):
        d = self.d
        self.assertEqual([len(d[k]) for k in ('profiles', 'classes', 'sessions')], [49, 7, 180])
        self.assertTrue(d['profiles'].profile_id.is_unique)
        self.assertTrue(d['classes'].class_id.is_unique)
        self.assertTrue(d['sessions'].session_id.is_unique)
        self.assertTrue(d['attempts'].attempt_id.is_unique)

    def test_referential_integrity_and_grade_consistency(self):
        p, c, s, a = (self.d[x] for x in ('profiles', 'classes', 'sessions', 'attempts'))
        pupils = p[p.role == 'student']
        teachers = set(p[p.role == 'teacher'].profile_id)
        self.assertTrue(set(c.teacher_id) <= teachers)
        self.assertTrue(set(pupils.class_id) <= set(c.class_id))
        self.assertTrue(set(s.student_id) <= set(pupils.profile_id))
        self.assertTrue(set(a.session_id) <= set(s.session_id))
        self.assertTrue((pupils.set_index('class_id').grade == c.set_index('class_id').grade.reindex(pupils.class_id).values).all())
        self.assertTrue(set(p.grade.dropna().astype(int)) <= set(range(6, 11)))
        self.assertEqual(len(p[p.role == 'teacher']), 4)

    def test_scores_derived_from_attempts(self):
        s, a = self.d['sessions'], self.d['attempts']
        grouped = a.groupby('session_id').agg(points=('earned_points', 'sum'), max_points=('max_points', 'sum'))
        merged = s.join(grouped, on='session_id', rsuffix='_derived')
        self.assertTrue((merged.points == merged.points_derived).all())
        self.assertTrue((merged.max_points == merged.max_points_derived).all())
        self.assertTrue(((100 * s.points / s.max_points - s.score_percent).abs() < .0051).all())
        self.assertTrue((a.earned_points.between(0, 1)).all())
        self.assertTrue(a.duplicated(['session_id', 'question_number']).eq(False).all())

    def test_topic_mode_and_time_constraints(self):
        s, a = self.d['sessions'], self.d['attempts']
        self.assertTrue(s['mode'].isin(MODES).all())
        self.assertTrue(s.literacy_area.isin(AREAS).all())
        self.assertTrue((pd.to_datetime(s.started_at, utc=True) < pd.to_datetime(s.completed_at, utc=True)).all())
        self.assertTrue(all(row.topic in TOPICS[row.literacy_area] for row in a.itertuples()))
        matching_area = a.merge(s[['session_id', 'literacy_area']], on='session_id', suffixes=('_attempt', '_session'))
        self.assertTrue((matching_area.literacy_area_attempt == matching_area.literacy_area_session).all())

    def test_each_class_nonempty(self):
        pupil = self.d['profiles'].query("role == 'student'")
        self.assertEqual(set(pupil.class_id), set(self.d['classes'].class_id))

    def test_reproducible_and_seed_changes(self):
        kwargs = dict(students=12, teachers=2, classes=3, sessions=18)
        a, b = generate(**kwargs, seed=1), generate(**kwargs, seed=1)
        for key in a:
            pd.testing.assert_frame_equal(a[key], b[key])
        c = generate(**kwargs, seed=2)
        self.assertNotEqual(a['sessions'].iloc[0].session_id, c['sessions'].iloc[0].session_id)

    def test_zero_sessions(self):
        d = generate(students=1, teachers=1, classes=1, sessions=0)
        self.assertEqual(len(d['sessions']), 0)
        self.assertEqual(len(d['attempts']), 0)
        self.assertEqual(len(d['profiles']), 2)

    def test_minimum_positive_configuration(self):
        d = generate(students=1, teachers=1, classes=1, sessions=1)
        self.assertGreaterEqual(len(d['attempts']), 10)

    def test_invalid_arguments(self):
        for kwargs in ({'students': 0}, {'teachers': 0}, {'classes': 0},
                       {'sessions': -1}, {'students': 1, 'classes': 2},
                       {'reference_date': '2026-02-30'}, {'reference_date': 'hello'},
                       {'seed': 2.4}):
            with self.subTest(kwargs=kwargs), self.assertRaises(ValueError):
                generate(**kwargs)

if __name__ == '__main__':
    unittest.main()
