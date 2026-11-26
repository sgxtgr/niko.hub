package domain

import (
	"time"

	"github.com/google/uuid"
)

type TestSession struct {
	ID         uuid.UUID  `json:"id"`
	TestID     uuid.UUID  `json:"testId"`
	VersionID  uuid.UUID  `json:"versionId"`
	Mode       string     `json:"mode"`
	Status     string     `json:"status"`
	StartedAt  time.Time  `json:"startedAt"`
	DeadlineAt *time.Time `json:"deadlineAt,omitempty"`
}

type SubmittedAnswer struct {
	QuestionID string
	Value      any
	AnswerType string
	AutoScore  *int
}

type Submission struct {
	ID            uuid.UUID `json:"id"`
	SessionID     uuid.UUID `json:"sessionId"`
	SubmittedAt   time.Time `json:"submittedAt"`
	Score         int       `json:"score"`
	GradingStatus string    `json:"gradingStatus"`
}

type Grade struct {
	QuestionID  string `json:"questionId"`
	CriterionID string `json:"criterionId"`
	Score       int    `json:"score"`
}

type ClassStats struct {
	ClassID      uuid.UUID `json:"classId"`
	StudentCount int       `json:"studentCount"`
	AverageScore float64   `json:"averageScore"`
	Topics       []any     `json:"topics"`
}
