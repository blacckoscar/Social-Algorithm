package store

import (
	"database/sql"
	"errors"

	"feedalgo/internal/models"

	"github.com/google/uuid"
)

func (s *Store) RecordEngagement(userID, postID string, typ models.EngagementType, watchSec int, commentID string) error {
	id := uuid.New().String()
	if typ == models.EngagementView {
		_, err := s.db.Exec(`
			INSERT INTO engagements (id, user_id, post_id, type, watch_sec, comment_id)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT(user_id, post_id, type) DO UPDATE SET watch_sec = watch_sec + excluded.watch_sec
		`, id, userID, postID, string(typ), watchSec, commentID)
		if err != nil {
			return err
		}
		return s.incrementPostCounters(postID, typ, watchSec)
	}
	res, err := s.db.Exec(`
		INSERT OR IGNORE INTO engagements (id, user_id, post_id, type, watch_sec, comment_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, userID, postID, string(typ), watchSec, commentID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 1 {
		return s.incrementPostCounters(postID, typ, watchSec)
	}
	return nil
}

func (s *Store) incrementPostCounters(postID string, typ models.EngagementType, watchSec int) error {
	switch typ {
	case models.EngagementView:
		_, err := s.db.Exec(
			`UPDATE posts SET view_count = view_count + 1, total_watch_sec = total_watch_sec + ? WHERE id = ?`,
			watchSec, postID,
		)
		return err
	case models.EngagementLike:
		_, err := s.db.Exec(`UPDATE posts SET like_count = like_count + 1 WHERE id = ?`, postID)
		return err
	case models.EngagementComment:
		_, err := s.db.Exec(`UPDATE posts SET comment_count = comment_count + 1 WHERE id = ?`, postID)
		return err
	case models.EngagementShare:
		_, err := s.db.Exec(`UPDATE posts SET share_count = share_count + 1 WHERE id = ?`, postID)
		return err
	}
	return nil
}

func (s *Store) UserAffinityByAuthor(userID string) (map[string]float64, error) {
	rows, err := s.db.Query(`
		SELECT p.author_id, 
		       SUM(CASE WHEN e.type = 'like' THEN 1.0 WHEN e.type = 'view' THEN 0.3 ELSE 0.5 END) AS affinity
		FROM engagements e
		JOIN posts p ON p.id = e.post_id
		WHERE e.user_id = ?
		GROUP BY p.author_id
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]float64)
	for rows.Next() {
		var authorID string
		var aff float64
		if err := rows.Scan(&authorID, &aff); err != nil {
			return nil, err
		}
		out[authorID] = aff
	}
	return out, rows.Err()
}

func (s *Store) AlreadySeenPostIDs(userID string, limit int) ([]string, error) {
	rows, err := s.db.Query(`
		SELECT post_id FROM engagements WHERE user_id = ? AND type = 'view' ORDER BY created_at DESC LIMIT ?
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (s *Store) HasEngagement(userID, postID string, typ models.EngagementType) (bool, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT 1 FROM engagements WHERE user_id = ? AND post_id = ? AND type = ?`,
		userID, postID, string(typ),
	).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}
