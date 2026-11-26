package exam

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestGradeCrowsKIM(t *testing.T) {
	path := filepath.Join("..", "..", "..", "content", "kim", "crows.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	kim, err := LoadKIM(data)
	if err != nil {
		t.Fatal(err)
	}
	answers := map[string]any{
		"crows-01": []any{"5", "3"},
		"crows-02": map[string]any{"1": "plus", "2": "minus", "3": "minus", "4": "plus"},
		"crows-04": "2",
	}
	result, err := kim.Grade(answers, map[string]int{"crows-03": 1})
	if err != nil {
		t.Fatal(err)
	}
	if result.PrimaryScore != 4 || result.MaximumScore != 5 || result.Status != StatusPendingExpertReview {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.ByQuestion["crows-01"] != 1 || result.ByQuestion["crows-02"] != 1 || result.ByQuestion["crows-03"] != 1 || result.ByQuestion["crows-04"] != 1 {
		t.Fatalf("unexpected question scores: %+v", result.ByQuestion)
	}
}

func TestGradeRejectsManualScoreAboveMaximum(t *testing.T) {
	kim := KIM{ID: "test", Questions: []Question{{ID: "q1", Grading: Grading{Mode: "manual", MaxScore: 2}}}}
	if _, err := kim.Grade(nil, map[string]int{"q1": 3}); err == nil {
		t.Fatal("expected score validation error")
	}
}

func TestLoadKIMRejectsDuplicateQuestionIDs(t *testing.T) {
	_, err := LoadKIM([]byte(`{"id":"test","questions":[{"id":"q1","grading":{"mode":"automatic","maxScore":1}},{"id":"q1","grading":{"mode":"automatic","maxScore":1}}]}`))
	if err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestExpectedJSONCanBeDecoded(t *testing.T) {
	var value any
	if err := json.Unmarshal([]byte("{\"a\":[\"1\",\"2\"]}"), &value); err != nil {
		t.Fatal(err)
	}
	if !equalAnswer(value, map[string]any{"a": []any{"2", "1"}}) {
		t.Fatal("expected object/selection to match")
	}
}

func TestEngineStopsAndGradesASession(t *testing.T) {
	kim := KIM{ID: "test", Questions: []Question{{ID: "q1", Grading: Grading{Mode: "automatic", MaxScore: 1, Expected: "42"}}}}
	engine := NewEngine(kim)
	session, err := engine.Start(time.Now(), uuid.New(), uuid.New(), uuid.New(), ModePractice, 0)
	if err != nil {
		t.Fatal(err)
	}
	stopped, result, err := engine.Submit(session.ID, time.Now(), map[string]any{"q1": "42"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if stopped.State != StateSubmitted || result.PrimaryScore != 1 {
		t.Fatalf("session=%+v result=%+v", stopped, result)
	}
}
