package recommendation

import (
	"fmt"
	"math"
	"niko-hub/recsys-service/internal/config"
	"niko-hub/recsys-service/internal/domain"
	"sort"
	"time"
)

type Engine struct{ cfg config.RecommendationConfig }
type topicAccumulator struct {
	weightedScore, totalWeight float64
	count                      int
}

func NewEngine(cfg config.RecommendationConfig) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Engine{cfg: cfg}, nil
}
func NormalizeScore(score, maxScore float64) (float64, error) {
	if math.IsNaN(score) || math.IsInf(score, 0) || math.IsNaN(maxScore) || math.IsInf(maxScore, 0) || maxScore <= 0 || score < 0 || score > maxScore {
		return 0, fmt.Errorf("invalid score or maximum score")
	}
	return score / maxScore, nil
}
func (e *Engine) RecencyWeight(answeredAt, now time.Time) float64 {
	days := math.Max(0, now.Sub(answeredAt).Hours()/24)
	return math.Pow(2, -days/e.cfg.HalfLifeDays)
}

// CalculateMastery ignores invalid observations and isolates each student's history.
func (e *Engine) CalculateMastery(studentID string, observations []domain.AnswerObservation, now time.Time) map[domain.TopicKey]domain.TopicMastery {
	accumulators := make(map[domain.TopicKey]topicAccumulator)
	for _, o := range observations {
		if o.StudentID != studentID || o.Topic == "" || o.LiteracyArea == "" || o.AnsweredAt.IsZero() || o.AnsweredAt.After(now) {
			continue
		}
		normalized, err := NormalizeScore(o.Score, o.MaxScore)
		if err != nil {
			continue
		}
		weight := e.RecencyWeight(o.AnsweredAt, now)
		key := domain.TopicKey{LiteracyArea: o.LiteracyArea, Topic: o.Topic}
		a := accumulators[key]
		a.weightedScore += weight * normalized
		a.totalWeight += weight
		a.count++
		accumulators[key] = a
	}
	result := make(map[domain.TopicKey]domain.TopicMastery)
	for key, a := range accumulators {
		mastery := (e.cfg.PriorWeight*e.cfg.PriorMastery + a.weightedScore) / (e.cfg.PriorWeight + a.totalWeight)
		result[key] = domain.TopicMastery{LiteracyArea: key.LiteracyArea, Topic: key.Topic, Mastery: mastery, Weakness: 1 - mastery, ObservationCount: a.count, EffectiveWeight: a.totalWeight}
	}
	return result
}
func (e *Engine) CalculateNovelty(lastAttempt, now time.Time) float64 {
	if lastAttempt.IsZero() {
		return 1
	}
	return math.Min(1, math.Max(0, now.Sub(lastAttempt).Hours()/24)/e.cfg.NoveltyDays)
}

// Rank expects eligible candidates and deduplicated observations from the repository.
func (e *Engine) Rank(studentID string, questions []domain.Question, observations []domain.AnswerObservation, now time.Time) []domain.Recommendation {
	masteryByTopic := e.CalculateMastery(studentID, observations, now)
	lastAttempts := make(map[domain.QuestionKey]time.Time)
	for _, o := range observations {
		if o.StudentID != studentID || o.AnsweredAt.IsZero() || o.AnsweredAt.After(now) {
			continue
		}
		key := domain.QuestionKey{VersionID: o.VersionID, QuestionID: o.QuestionID}
		if o.AnsweredAt.After(lastAttempts[key]) {
			lastAttempts[key] = o.AnsweredAt
		}
	}
	result := make([]domain.Recommendation, 0, len(questions))
	seen := make(map[domain.QuestionKey]bool)
	for _, q := range questions {
		if q.TestID == "" || q.VersionID == "" || q.QuestionID == "" || q.LiteracyArea == "" || q.Topic == "" {
			continue
		}
		key := domain.QuestionKey{VersionID: q.VersionID, QuestionID: q.QuestionID}
		if seen[key] {
			continue
		}
		seen[key] = true
		mastery := e.cfg.PriorMastery
		if topic, ok := masteryByTopic[domain.TopicKey{LiteracyArea: q.LiteracyArea, Topic: q.Topic}]; ok {
			mastery = topic.Mastery
		}
		weakness := 1 - mastery
		novelty := e.CalculateNovelty(lastAttempts[key], now)
		result = append(result, domain.Recommendation{Question: q, Mastery: mastery, Weakness: weakness, Novelty: novelty, Priority: e.cfg.WeaknessWeight*weakness + e.cfg.NoveltyWeight*novelty})
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i], result[j]
		if a.Priority != b.Priority {
			return a.Priority > b.Priority
		}
		x, y := a.Question, b.Question
		if x.LiteracyArea != y.LiteracyArea {
			return x.LiteracyArea < y.LiteracyArea
		}
		if x.Topic != y.Topic {
			return x.Topic < y.Topic
		}
		if x.TestID != y.TestID {
			return x.TestID < y.TestID
		}
		if x.VersionID != y.VersionID {
			return x.VersionID < y.VersionID
		}
		return x.QuestionID < y.QuestionID
	})
	if len(masteryByTopic) == 0 {
		// Round-robin across literacy areas, preserving rank within each area.
		groups := make(map[string][]domain.Recommendation)
		areas := []string{}
		for _, r := range result {
			a := r.Question.LiteracyArea
			if _, ok := groups[a]; !ok {
				areas = append(areas, a)
			}
			groups[a] = append(groups[a], r)
		}
		result = result[:0]
		for len(result) < len(seen) {
			for _, a := range areas {
				if len(groups[a]) > 0 {
					result = append(result, groups[a][0])
					groups[a] = groups[a][1:]
				}
			}
		}
	}
	return result
}
