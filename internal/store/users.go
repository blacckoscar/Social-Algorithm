package store

import (
	"database/sql"
	"errors"
	"strings"

	"feedalgo/internal/models"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func isUniqueErr(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE")
}

var ErrUserNotFound = errors.New("user not found")
var ErrUserExists = errors.New("user already exists")

func (s *Store) UserByID(id string) (*models.User, string, error) {
	var u models.User
	var hash string
	err := s.db.QueryRow(
		`SELECT id, handle, email, password_hash, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&u.ID, &u.Handle, &u.Email, &hash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrUserNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

func (s *Store) UserByHandle(handle string) (*models.User, string, error) {
	var u models.User
	var hash string
	err := s.db.QueryRow(
		`SELECT id, handle, email, password_hash, created_at FROM users WHERE handle = ?`,
		handle,
	).Scan(&u.ID, &u.Handle, &u.Email, &hash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrUserNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

func (s *Store) CreateUser(handle, email, passwordHash string) (*models.User, error) {
	id := uuid.New().String()
	_, err := s.db.Exec(
		`INSERT INTO users (id, handle, email, password_hash) VALUES (?, ?, ?, ?)`,
		id, handle, email, passwordHash,
	)
	if err != nil {
		if isUniqueErr(err) {
			return nil, ErrUserExists
		}
		return nil, err
	}
	u, _, _ := s.UserByID(id)
	return u, nil
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
