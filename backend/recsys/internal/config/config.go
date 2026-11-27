package config

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

type RecommendationConfig struct {
	PriorMastery, PriorWeight, HalfLifeDays, NoveltyDays, WeaknessWeight, NoveltyWeight float64
}

func DefaultRecommendationConfig() RecommendationConfig {
	return RecommendationConfig{PriorMastery: .5, PriorWeight: 3, HalfLifeDays: 30, NoveltyDays: 14, WeaknessWeight: .8, NoveltyWeight: .2}
}
func (c RecommendationConfig) Validate() error {
	for _, v := range []float64{c.PriorMastery, c.PriorWeight, c.HalfLifeDays, c.NoveltyDays, c.WeaknessWeight, c.NoveltyWeight} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("configuration values must be finite")
		}
	}
	if c.PriorMastery < 0 || c.PriorMastery > 1 {
		return fmt.Errorf("prior mastery outside [0,1]")
	}
	if c.PriorWeight <= 0 || c.HalfLifeDays <= 0 || c.NoveltyDays <= 0 {
		return fmt.Errorf("weights and periods must be positive")
	}
	if c.WeaknessWeight < 0 || c.NoveltyWeight < 0 || math.Abs(c.WeaknessWeight+c.NoveltyWeight-1) > 1e-9 {
		return fmt.Errorf("ranking weights must be nonnegative and sum to one")
	}
	return nil
}

// FromEnv loads optional overrides; invalid values fail startup.
func FromEnv() (RecommendationConfig, error) {
	c := DefaultRecommendationConfig()
	for _, item := range []struct {
		name   string
		target *float64
	}{
		{"RECSYS_PRIOR_MASTERY", &c.PriorMastery}, {"RECSYS_PRIOR_WEIGHT", &c.PriorWeight},
		{"RECSYS_HALF_LIFE_DAYS", &c.HalfLifeDays}, {"RECSYS_NOVELTY_DAYS", &c.NoveltyDays},
		{"RECSYS_WEAKNESS_WEIGHT", &c.WeaknessWeight}, {"RECSYS_NOVELTY_WEIGHT", &c.NoveltyWeight},
	} {
		if raw, ok := os.LookupEnv(item.name); ok {
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return c, fmt.Errorf("invalid %s", item.name)
			}
			*item.target = v
		}
	}
	return c, c.Validate()
}
