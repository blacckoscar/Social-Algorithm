package config

import (
	"os"
	"strconv"
)

type Config struct {
	HTTPPort       int
	DBPath         string
	JWTSecret      string
	Algorithm      AlgorithmConfig
}

type AlgorithmConfig struct {
	// Recency decay: score *= e^(-DecayLambda * hours_old)
	RecencyDecayLambda float64
	// Weights for engagement components (likes, comments, shares, completion)
	WeightLikes      float64
	WeightComments   float64
	WeightShares     float64
	WeightCompletion float64
	// Exploration: fraction of feed that is random/discovery (0.0-1.0)
	ExplorationRate float64
	// Max age in hours for recency boost (older = floor)
	RecencyMaxHours float64
	// Affinity weight: how much user's past behavior with creator matters
	AffinityWeight float64
}

func Load() *Config {
	recencyDecay, _ := strconv.ParseFloat(getEnv("RECENCY_DECAY", "0.08"), 64)
	exploration, _ := strconv.ParseFloat(getEnv("EXPLORATION_RATE", "0.15"), 64)
	recencyMax, _ := strconv.ParseFloat(getEnv("RECENCY_MAX_HOURS", "168"), 64) // 1 week
	affinity, _ := strconv.ParseFloat(getEnv("AFFINITY_WEIGHT", "2.0"), 64)

	return &Config{
		HTTPPort:   getEnvInt("PORT", 8080),
		DBPath:     getEnv("DB_PATH", "./data/feedalgo.db"),
		JWTSecret:  getEnv("JWT_SECRET", "change-me-in-production"),
		Algorithm: AlgorithmConfig{
			RecencyDecayLambda:  recencyDecay,
			WeightLikes:        1.0,
			WeightComments:     2.0,
			WeightShares:       3.0,
			WeightCompletion:   2.5,
			ExplorationRate:    exploration,
			RecencyMaxHours:    recencyMax,
			AffinityWeight:     affinity,
		},
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return defaultVal
}
