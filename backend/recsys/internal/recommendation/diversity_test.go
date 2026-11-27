package recommendation

import (
	"niko-hub/recsys-service/internal/domain"
	"testing"
	"time"
)

func TestColdStartDiversity(t *testing.T) {
	e := createEngine(t)
	qs := []domain.Question{{TestID: "t", VersionID: "v", QuestionID: "1", LiteracyArea: "a", Topic: "x"}, {TestID: "t", VersionID: "v", QuestionID: "2", LiteracyArea: "a", Topic: "x"}, {TestID: "t", VersionID: "v", QuestionID: "3", LiteracyArea: "b", Topic: "y"}}
	r := e.Rank("s", qs, nil, time.Now())
	if len(r) != 3 || r[0].Question.LiteracyArea == r[1].Question.LiteracyArea {
		t.Fatal(r)
	}
}
func TestInvalidCandidatesAndObservations(t *testing.T) {
	e := createEngine(t)
	now := time.Now()
	obs := []domain.AnswerObservation{{StudentID: "s", LiteracyArea: "a", Topic: "x", Score: 2, MaxScore: 1, AnsweredAt: now}, {StudentID: "s", LiteracyArea: "a", Topic: "x", Score: 0, MaxScore: 1, AnsweredAt: now.Add(time.Hour)}}
	if len(e.CalculateMastery("s", obs, now)) != 0 {
		t.Fatal("invalid observation accepted")
	}
	if len(e.Rank("s", []domain.Question{{}}, obs, now)) != 0 {
		t.Fatal("invalid candidate accepted")
	}
}
