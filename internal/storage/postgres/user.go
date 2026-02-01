package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"note-service/internal/models"
	"note-service/internal/storage"

	"github.com/lib/pq"
)

type UserStorage interface {
	Create(user *models.User) error
	FindByNameAndPass(user *models.User) error
}

type userStorage struct {
	*Storage
}

func NewUserStorage(s *Storage) UserStorage {
	return &userStorage{s}
}

func (s *userStorage) Create(user *models.User) error {
	const op = "storage.postgres.user.create"
	query := "INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id"
	err := s.db.QueryRow(query, user.Username, user.Password).Scan(&user.ID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return fmt.Errorf("%s: %w", op, err)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *userStorage) FindByNameAndPass(user *models.User) error {
	query := "SELECT id, created_at FROM users WHERE username = $1 AND password = $2"

	err := s.db.QueryRow(query, user.Username, user.Password).Scan(
		&user.ID,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return storage.ErrNotFound
		}
		return err
	}

	return nil
}
