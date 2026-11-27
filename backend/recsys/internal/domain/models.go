package domain

import "time"

type TopicKey struct{ LiteracyArea, Topic string }
type QuestionKey struct{ VersionID, QuestionID string }
type AnswerObservation struct {
	SubmissionID, StudentID, TestID, VersionID, QuestionID string
	LiteracyArea, Topic                                    string
	Score, MaxScore                                        float64
	AnsweredAt                                             time.Time
}
type Question struct{ TestID, VersionID, QuestionID, LiteracyArea, Topic string }
type TopicMastery struct {
	LiteracyArea, Topic string
	Mastery, Weakness   float64
	ObservationCount    int
	EffectiveWeight     float64
}
type Recommendation struct {
	Question                             Question
	Mastery, Weakness, Novelty, Priority float64
}
