package algorithm

import (
	"math"
	"math/rand"
	"time"

	"feedalgo/internal/config"
	"feedalgo/internal/models"
)

// Scorer computes a single post's feed score (engagement + recency + affinity).
type Scorer struct {
	cfg *config.AlgorithmConfig
}

func NewScorer(cfg *config.AlgorithmConfig) *Scorer {
	return &Scorer{cfg: cfg}
}

// Score returns a non-negative score for ranking. Higher = more likely to be engaging.
func (s *Scorer) Score(p models.Post, affinity float64, now time.Time) float64 {
	engagement := s.engagementScore(p)
	recency := s.recencyScore(p.CreatedAt, now)
	aff := 1.0
	if affinity > 0 {
		aff = 1.0 + s.cfg.AffinityWeight*math.Log1p(affinity)
	}
	score := engagement * recency * aff
	if score < 0 {
		return 0
	}
	return score
}

func (s *Scorer) engagementScore(p models.Post) float64 {
	views := float64(p.ViewCount) + 1
	likes := s.cfg.WeightLikes * float64(p.LikeCount)
	comments := s.cfg.WeightComments * float64(p.CommentCount)
	shares := s.cfg.WeightShares * float64(p.ShareCount)
	completion := 0.0
	if p.DurationSec > 0 && p.ViewCount > 0 && p.TotalWatchSec > 0 {
		completion = s.cfg.WeightCompletion * float64(p.TotalWatchSec) / float64(int64(p.DurationSec)*p.ViewCount+1)
		if completion > s.cfg.WeightCompletion {
			completion = s.cfg.WeightCompletion
		}
	}
	return (likes + comments + shares + completion) / views
}

func (s *Scorer) recencyScore(createdAt, now time.Time) float64 {
	hours := now.Sub(createdAt).Hours()
	if hours < 0 {
		hours = 0
	}
	if hours > s.cfg.RecencyMaxHours {
		hours = s.cfg.RecencyMaxHours
	}
	return math.Exp(-s.cfg.RecencyDecayLambda * hours)
}

// RankFeed returns posts sorted by score (best first), with optional exploration slots.
func (s *Scorer) RankFeed(posts []models.Post, affinityByAuthor map[string]float64, now time.Time) []models.FeedItem {
	if len(posts) == 0 {
		return nil
	}
	items := make([]models.FeedItem, 0, len(posts))
	for _, p := range posts {
		aff := affinityByAuthor[p.AuthorID]
		score := s.Score(p, aff, now)
		items = append(items, models.FeedItem{Post: p, Score: score})
	}
	// Sort by score descending (simple sort)
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].Score > items[i].Score {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	return items
}

// InjectExploration swaps in random "discovery" posts so the feed isn't a pure filter bubble.
func InjectExploration(items []models.FeedItem, pool []models.Post, explorationRate float64, rng *rand.Rand) []models.FeedItem {
	if explorationRate <= 0 || len(pool) == 0 || rng == nil {
		return items
	}
	inFeed := make(map[string]bool)
	for _, it := range items {
		inFeed[it.Post.ID] = true
	}
	var discovery []models.Post
	for _, p := range pool {
		if !inFeed[p.ID] {
			discovery = append(discovery, p)
		}
	}
	if len(discovery) == 0 {
		return items
	}
	nExplore := int(float64(len(items)) * explorationRate)
	if nExplore > len(discovery) {
		nExplore = len(discovery)
	}
	for i := len(discovery) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		discovery[i], discovery[j] = discovery[j], discovery[i]
	}
	replaceIdx := make(map[int]bool)
	for len(replaceIdx) < nExplore {
		replaceIdx[rng.Intn(len(items))] = true
	}
	result := make([]models.FeedItem, len(items))
	exploreIdx := 0
	for i := range items {
		if replaceIdx[i] && exploreIdx < len(discovery) {
			result[i] = models.FeedItem{Post: discovery[exploreIdx], Score: 0}
			exploreIdx++
		} else {
			result[i] = items[i]
		}
	}
	return result
}
