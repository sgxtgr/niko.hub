package exam

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type KIM struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Questions []Question `json:"questions"`
}

type Question struct {
	ID            string  `json:"id"`
	Type          string  `json:"type"`
	MaxScore      int     `json:"maxScore"`
	CorrectAnswer any     `json:"correctAnswer"`
	Grading       Grading `json:"grading"`
}

type Grading struct {
	Mode     string `json:"mode"`
	MaxScore int    `json:"maxScore"`
	Expected any    `json:"expected"`
}

type Result struct {
	PrimaryScore int            `json:"primaryScore"`
	MaximumScore int            `json:"maximumScore"`
	Status       string         `json:"status"`
	ByQuestion   map[string]int `json:"byQuestion"`
}

const (
	StatusChecked             = "checked"
	StatusPendingExpertReview = "pending_expert_review"
)

func LoadKIM(data []byte) (KIM, error) {
	var kim KIM
	if err := json.Unmarshal(data, &kim); err != nil {
		return KIM{}, fmt.Errorf("decode KIM: %w", err)
	}
	if strings.TrimSpace(kim.ID) == "" || len(kim.Questions) == 0 {
		return KIM{}, ErrInvalidAnswer
	}
	seen := make(map[string]struct{}, len(kim.Questions))
	for i := range kim.Questions {
		question := &kim.Questions[i]
		if question.Grading.Mode == "" {
			switch question.Type {
			case "short":
				question.Grading.Mode = "automatic"
			case "extended":
				question.Grading.Mode = "manual"
			}
			if question.Grading.MaxScore == 0 && question.MaxScore > 0 {
				question.Grading.MaxScore = question.MaxScore
			}
			if question.Grading.Expected == nil && question.CorrectAnswer != nil {
				question.Grading.Expected = question.CorrectAnswer
			}
		}
		if strings.TrimSpace(question.ID) == "" || question.Grading.MaxScore < 0 {
			return KIM{}, ErrInvalidAnswer
		}
		if _, ok := seen[question.ID]; ok {
			return KIM{}, fmt.Errorf("duplicate question id %q", question.ID)
		}
		seen[question.ID] = struct{}{}
		if question.Grading.Mode != "automatic" && question.Grading.Mode != "manual" {
			return KIM{}, fmt.Errorf("question %q has unsupported grading mode", question.ID)
		}
	}
	return kim, nil
}

// Grade compares automatic answers with the expected JSON from the KIM and
// combines them with teacher scores for manual questions.
func (kim KIM) Grade(answers map[string]any, teacherScores map[string]int) (Result, error) {
	result := Result{Status: StatusChecked, ByQuestion: make(map[string]int, len(kim.Questions))}
	for _, question := range kim.Questions {
		result.MaximumScore += question.Grading.MaxScore
		score := 0
		switch question.Grading.Mode {
		case "automatic":
			if value, ok := answers[question.ID]; ok && equalAnswer(value, expectedAnswer(question.Grading.Expected)) {
				score = question.Grading.MaxScore
			}
		case "manual":
			result.Status = StatusPendingExpertReview
			if value, ok := teacherScores[question.ID]; ok {
				if value < 0 || value > question.Grading.MaxScore {
					return Result{}, fmt.Errorf("question %q: %w", question.ID, ErrScoreOutOfRange)
				}
				score = value
			}
		default:
			return Result{}, ErrInvalidAnswer
		}
		result.ByQuestion[question.ID] = score
		result.PrimaryScore += score
	}
	return result, nil
}

// KIM expected values are grouped by answer-control ID. The API answer for a
// question contains the value of that control, so unwrap the one-level wrapper
// before comparing it with the student's value.
func expectedAnswer(value any) any {
	object, ok := value.(map[string]any)
	if !ok || len(object) != 1 {
		return value
	}
	for _, item := range object {
		return item
	}
	return value
}

func equalAnswer(left, right any) bool {
	return bytes.Equal(canonicalJSON(left), canonicalJSON(right))
}

func canonicalJSON(value any) []byte {
	switch typed := value.(type) {
	case []any:
		values := make([]string, len(typed))
		for i, item := range typed {
			values[i] = string(canonicalJSON(item))
		}
		sort.Strings(values)
		return []byte("[" + strings.Join(values, ",") + "]")
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		var b strings.Builder
		b.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			keyJSON, _ := json.Marshal(key)
			b.Write(keyJSON)
			b.WriteByte(':')
			b.Write(canonicalJSON(typed[key]))
		}
		b.WriteByte('}')
		return []byte(b.String())
	default:
		encoded, _ := json.Marshal(value)
		return encoded
	}
}
