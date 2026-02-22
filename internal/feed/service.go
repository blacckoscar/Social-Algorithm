package feed

import (
	"math/rand"
	"time"

	"feedalgo/internal/algorithm"
	"feedalgo/internal/config"
	"feedalgo/internal/models"
	"feedalgo/internal/store"
)

const defaultFeedLimit = 50
const scoringPoolLimit = 500

type Service struct {
	store   *store.Store
	scorer  *algorithm.Scorer
	explore float64
	rng     *rand.Rand
}

func NewService(st *store.Store, cfg *config.Config) *Service {
	return &Service{
		store:   st,
		scorer:  algorithm.NewScorer(&cfg.Algorithm),
		explore: cfg.Algorithm.ExplorationRate,
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// GetFeed returns a personalized, ranked feed for the user (or trending for anonymous).
func (s *Service) GetFeed(userID string, limit int) ([]models.FeedItem, error) {
	if limit <= 0 {
		limit = defaultFeedLimit
	}
	if limit > 100 {
		limit = 100
	}
	// Fetch more candidates for ranking and exploration pool
	pool, err := s.store.ListAllPostsForScoring(scoringPoolLimit)
	if err != nil {
		return nil, err
	}
	if len(pool) == 0 {
		return nil, nil
	}
	affinity := make(map[string]float64)
	if userID != "" {
		affinity, _ = s.store.UserAffinityByAuthor(userID)
		// Optionally exclude already-seen (e.g. last 100 views) to avoid repetition
		seen, _ := s.store.AlreadySeenPostIDs(userID, 200)
		seenSet := make(map[string]bool)
		for _, id := range seen {
			seenSet[id] = true
		}
		var filtered []models.Post
		for _, p := range pool {
			if !seenSet[p.ID] {
				filtered = append(filtered, p)
			}
		}
		if len(filtered) > 0 {
			pool = filtered
		}
	}
	now := time.Now()
	ranked := s.scorer.RankFeed(pool, affinity, now)
	if limit < len(ranked) {
		ranked = ranked[:limit]
	}
	// Exploration: inject discovery posts (full pool for discovery set)
	fullPool, _ := s.store.ListAllPostsForScoring(scoringPoolLimit)
	ranked = algorithm.InjectExploration(ranked, fullPool, s.explore, s.rng)
	return ranked, nil
}
