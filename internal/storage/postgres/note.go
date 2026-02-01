package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"note-service/internal/models"
	"note-service/internal/storage"
	"strings"
)

type NoteStorage interface {
	// Create создает заметку
	Create(note *models.Note) error

	// GetByID возвращает заметку по ID
	GetByID(noteID int) (*models.Note, error)

	// GetByUserID возвращает список заметок пользователя с лимитом, оффсетом и сортировкой
	GetByUserID(userID, limit, offset int, sort string) ([]*models.Note, error)

	// Update обновляет заметку
	Update(note *models.Note) error

	// Delete удаляет заметку
	Delete(noteID int) error
}

type noteStorage struct {
	*Storage
}

func NewNoteStorage(s *Storage) NoteStorage {
	return &noteStorage{s}
}

func (n noteStorage) Create(note *models.Note) error {
	query := `INSERT INTO notes (user_id, title, content) VALUES ($1, $2, $3) RETURNING id;`
	err := n.db.QueryRow(query, note.UserID, note.Title, note.Content).Scan(&note.ID)
	if err != nil {
		return err
	}

	return nil
}

func (n noteStorage) GetByID(noteID int) (*models.Note, error) {
	note := &models.Note{}
	query := `SELECT id, user_id, title, content, created_at, updated_at FROM notes WHERE id = $1`

	err := n.db.QueryRow(query, noteID).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Content,
		&note.CreatedAt,
		&note.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	return note, nil
}

func (n noteStorage) GetByUserID(userID, limit, offset int, sort string) ([]*models.Note, error) {
	order := "ASC"

	if strings.ToLower(sort) == "desc" {
		order = "DESC"
	}
	query := fmt.Sprintf(
		`SELECT id, user_id, title, content, created_at, updated_at
				FROM notes
     			WHERE user_id = $1
     			ORDER BY created_at %s
     			LIMIT $2 OFFSET $3`,
		order,
	)
	rows, err := n.db.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := make([]*models.Note, 0, limit)
	for rows.Next() {
		note := &models.Note{}
		if err := rows.Scan(&note.ID,
			&note.UserID,
			&note.Title,
			&note.Content,
			&note.CreatedAt,
			&note.UpdatedAt); err != nil {
			return nil, err
		}

		notes = append(notes, note)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notes, nil
}

func (n noteStorage) Update(note *models.Note) error {
	query := `
		UPDATE notes
		SET title = $1, content = $2, updated_at = now()
		WHERE id = $3
	`
	res, err := n.db.Exec(query, note.Title, note.Content, note.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return storage.ErrNotFound
	}

	return nil
}

func (n noteStorage) Delete(noteID int) error {
	query := `DELETE FROM notes WHERE id = $1`

	res, err := n.db.Exec(query, noteID)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return storage.ErrNotFound
	}

	return nil
}
