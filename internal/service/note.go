package service

import (
	"errors"
	"note-service/internal/models"
	"note-service/internal/models/dto"
	"note-service/internal/storage"
	"note-service/internal/storage/postgres"
	"time"
)

type NoteService interface {
	// Create добавляет новую заметку
	Create(userID int, dto *dto.CreateNoteDTO) error

	// GetNote возвращает заметку
	GetNote(userID int, noteID int) (*models.Note, error)

	// GetNotes возвращает список заметок пользователя с лимитом, оффсетом и сортировкой
	GetNotes(userID int, dto dto.GetNotesDTO) ([]*models.Note, error)

	// Update обновляет заметку
	Update(userID, noteID int, dto *dto.UpdateNoteDTO) error

	// Delete удаляет заметку
	Delete(userID, noteID int) error
}

type noteService struct {
	storage postgres.NoteStorage
}

func NewNoteService(storage postgres.NoteStorage) NoteService {
	return &noteService{storage: storage}
}

func (n noteService) Create(userID int, dto *dto.CreateNoteDTO) error {
	note := &models.Note{
		UserID:    userID,
		Title:     dto.Title,
		Content:   dto.Content,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := n.storage.Create(note)
	if err != nil {
		return ErrInternal
	}

	return nil
}

func (n noteService) GetNote(userID int, noteID int) (*models.Note, error) {
	note, err := n.storage.GetByID(noteID)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, ErrInternal
	}

	if note.UserID != userID {
		return nil, ErrAccessDenied
	}

	return note, nil
}

func (n noteService) GetNotes(userID int, dto dto.GetNotesDTO) ([]*models.Note, error) {
	notes, err := n.storage.GetByUserID(userID, dto.Limit, dto.Offset, dto.Sort)
	if err != nil {
		return nil, ErrInternal
	}

	return notes, nil
}

func (n noteService) Update(userID, noteID int, dto *dto.UpdateNoteDTO) error {
	note, err := n.storage.GetByID(noteID)
	if errors.Is(err, storage.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return ErrInternal
	}

	if note.UserID != userID {
		return ErrAccessDenied
	}

	note.Title = dto.Title
	note.Content = dto.Content
	note.UpdatedAt = time.Now()

	err = n.storage.Update(note)
	if err != nil {
		return ErrInternal
	}

	return nil
}

func (n noteService) Delete(userID, noteID int) error {
	note, err := n.storage.GetByID(noteID)
	if errors.Is(err, storage.ErrNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return ErrInternal
	}

	if note.UserID != userID {
		return ErrAccessDenied
	}

	err = n.storage.Delete(noteID)
	if err != nil {
		return ErrInternal
	}

	return nil
}
