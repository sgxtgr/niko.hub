package recommendation

import (
	"math"
	"niko-hub/recsys-service/internal/config"
	"niko-hub/recsys-service/internal/domain"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)

func createEngine(t *testing.T) *Engine {
	t.Helper()
	e, err := NewEngine(config.DefaultRecommendationConfig())
	if err != nil {
		t.Fatal(err)
	}
	return e
}
func assertClose(t *testing.T, a, b float64) {
	t.Helper()
	if math.IsNaN(a) || math.Abs(a-b) > 1e-9 {
		t.Fatalf("expected %v, got %v", b, a)
	}
}
func question(topic string) domain.Question {
	return domain.Question{TestID: "test-1", VersionID: "version-1", QuestionID: topic + "-1", LiteracyArea: "mathematical", Topic: topic}
}
func observation(student, topic string, score float64) domain.AnswerObservation {
	return domain.AnswerObservation{StudentID: student, LiteracyArea: "mathematical", Topic: topic, Score: score, MaxScore: 1, AnsweredAt: now}
}
func TestNormalizeScore(t *testing.T) {
	v, err := NormalizeScore(1, 4)
	if err != nil {
		t.Fatal(err)
	}
	assertClose(t, v, .25)
}
func TestInvalidScore(t *testing.T) {
	for _, c := range [][2]float64{{-1, 4}, {5, 4}, {1, 0}, {1, -2}, {math.NaN(), 4}, {1, math.Inf(1)}} {
		if _, err := NormalizeScore(c[0], c[1]); err == nil {
			t.Errorf("expected error for %v", c)
		}
	}
}
func TestRecencyWeight(t *testing.T) {
	e := createEngine(t)
	for _, c := range []struct {
		days   int
		weight float64
	}{{0, 1}, {30, .5}, {60, .25}} {
		assertClose(t, e.RecencyWeight(now.Add(-time.Duration(c.days)*24*time.Hour), now), c.weight)
	}
}
func TestCalculateMastery(t *testing.T) {
	e := createEngine(t)
	var obs []domain.AnswerObservation
	for _, s := range []float64{0, .5, .5, 1, 0} {
		obs = append(obs, observation("student-1", "fractions", s))
	}
	v, ok := e.CalculateMastery("student-1", obs, now)[domain.TopicKey{LiteracyArea: "mathematical", Topic: "fractions"}]
	if !ok || v.ObservationCount != 5 {
		t.Fatal("incorrect observation count")
	}
	assertClose(t, v.Mastery, .4375)
	assertClose(t, v.Weakness, .5625)
}
func TestCalculateNovelty(t *testing.T) {
	e := createEngine(t)
	assertClose(t, e.CalculateNovelty(time.Time{}, now), 1)
	assertClose(t, e.CalculateNovelty(now, now), 0)
	assertClose(t, e.CalculateNovelty(now.Add(-7*24*time.Hour), now), .5)
	assertClose(t, e.CalculateNovelty(now.Add(-14*24*time.Hour), now), 1)
}
func TestColdStart(t *testing.T) {
	r := createEngine(t).Rank("student-1", []domain.Question{question("fractions")}, nil, now)
	if len(r) != 1 {
		t.Fatal("expected one recommendation")
	}
	assertClose(t, r[0].Mastery, .5)
	assertClose(t, r[0].Weakness, .5)
	assertClose(t, r[0].Novelty, 1)
	assertClose(t, r[0].Priority, .6)
}
func TestWeakTopicHasHigherPriority(t *testing.T) {
	r := createEngine(t).Rank("student-1", []domain.Question{question("geometry"), question("fractions")}, []domain.AnswerObservation{observation("student-1", "fractions", 0), observation("student-1", "geometry", 1)}, now)
	if len(r) != 2 || r[0].Question.Topic != "fractions" {
		t.Fatal("weak topic must rank first")
	}
}
func TestStudentIsolation(t *testing.T) {
	if len(createEngine(t).CalculateMastery("student-1", []domain.AnswerObservation{observation("student-2", "fractions", 0)}, now)) != 0 {
		t.Fatal("another student's data included")
	}
}
func TestInvalidConfiguration(t *testing.T) {
	c := config.DefaultRecommendationConfig()
	c.HalfLifeDays = 0
	if _, err := NewEngine(c); err == nil {
		t.Fatal("expected error")
	}
}
func TestDuplicateQuestions(t *testing.T) {
	q := question("fractions")
	if len(createEngine(t).Rank("student-1", []domain.Question{q, q}, nil, now)) != 1 {
		t.Fatal("duplicate candidate")
	}
}
