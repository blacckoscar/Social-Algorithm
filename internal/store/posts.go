package store

import (
	"database/sql"
	"errors"

	"feedalgo/internal/models"

	"github.com/google/uuid"
)

var ErrPostNotFound = errors.New("post not found")

func (s *Store) CreatePost(authorID, kind, caption, mediaURL string, durationSec int) (*models.Post, error) {
	id := uuid.New().String()
	_, err := s.db.Exec(
		`INSERT INTO posts (id, author_id, kind, caption, media_url, duration_sec) VALUES (?, ?, ?, ?, ?, ?)`,
		id, authorID, kind, caption, mediaURL, durationSec,
	)
	if err != nil {
		return nil, err
	}
	return s.PostByID(id)
}

func (s *Store) PostByID(id string) (*models.Post, error) {
	var p models.Post
	var authorHandle sql.NullString
	err := s.db.QueryRow(`
		SELECT p.id, p.author_id, u.handle, p.kind, p.caption, p.media_url, p.duration_sec,
		       p.created_at, p.view_count, p.like_count, p.comment_count, p.share_count, p.total_watch_sec
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.id = ?
	`, id).Scan(
		&p.ID, &p.AuthorID, &authorHandle, &p.Kind, &p.Caption, &p.MediaURL, &p.DurationSec,
		&p.CreatedAt, &p.ViewCount, &p.LikeCount, &p.CommentCount, &p.ShareCount, &p.TotalWatchSec,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPostNotFound
	}
	if err != nil {
		return nil, err
	}
	if authorHandle.Valid {
		p.AuthorHandle = authorHandle.String
	}
	return &p, nil
}

func (s *Store) ListPostsForFeed(limit int, excludeIDs []string) ([]models.Post, error) {
	query := `
		SELECT p.id, p.author_id, u.handle, p.kind, p.caption, p.media_url, p.duration_sec,
		       p.created_at, p.view_count, p.like_count, p.comment_count, p.share_count, p.total_watch_sec
		FROM posts p
		JOIN users u ON u.id = p.author_id
		ORDER BY p.created_at DESC
		LIMIT ?
	`
	args := []interface{}{limit}
	if len(excludeIDs) > 0 {
		placeholders := "?,"
		for i := 0; i < len(excludeIDs)-1; i++ {
			placeholders += "?,"
		}
		placeholders = placeholders[:len(placeholders)-1]
		query = `SELECT p.id, p.author_id, u.handle, p.kind, p.caption, p.media_url, p.duration_sec,
		       p.created_at, p.view_count, p.like_count, p.comment_count, p.share_count, p.total_watch_sec
		FROM posts p
		JOIN users u ON u.id = p.author_id
		WHERE p.id NOT IN (` + placeholders + `)
		ORDER BY p.created_at DESC
		LIMIT ?`
		for _, id := range excludeIDs {
			args = append(args, id)
		}
		args = append(args, limit)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Post
	for rows.Next() {
		var p models.Post
		var authorHandle sql.NullString
		err := rows.Scan(
			&p.ID, &p.AuthorID, &authorHandle, &p.Kind, &p.Caption, &p.MediaURL, &p.DurationSec,
			&p.CreatedAt, &p.ViewCount, &p.LikeCount, &p.CommentCount, &p.ShareCount, &p.TotalWatchSec,
		)
		if err != nil {
			return nil, err
		}
		if authorHandle.Valid {
			p.AuthorHandle = authorHandle.String
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) ListAllPostsForScoring(limit int) ([]models.Post, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.author_id, u.handle, p.kind, p.caption, p.media_url, p.duration_sec,
		       p.created_at, p.view_count, p.like_count, p.comment_count, p.share_count, p.total_watch_sec
		FROM posts p
		JOIN users u ON u.id = p.author_id
		ORDER BY p.created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Post
	for rows.Next() {
		var p models.Post
		var authorHandle sql.NullString
		err := rows.Scan(
			&p.ID, &p.AuthorID, &authorHandle, &p.Kind, &p.Caption, &p.MediaURL, &p.DurationSec,
			&p.CreatedAt, &p.ViewCount, &p.LikeCount, &p.CommentCount, &p.ShareCount, &p.TotalWatchSec,
		)
		if err != nil {
			return nil, err
		}
		if authorHandle.Valid {
			p.AuthorHandle = authorHandle.String
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
