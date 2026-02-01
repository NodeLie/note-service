package service

import (
	"errors"
	"note-service/internal/models"
	"note-service/internal/models/dto"
	"note-service/internal/storage"
	"note-service/internal/storage/postgres"
)

type UserService interface {
	Create(dto *dto.CreateUserDTO) error
	GetUserID(authDTO *dto.AuthDTO) (int, error)
}

type userService struct {
	storage postgres.UserStorage
}

func NewUserService(s postgres.UserStorage) UserService {
	return &userService{storage: s}
}

func (s *userService) Create(dto *dto.CreateUserDTO) error {
	user := &models.User{
		Username: dto.Username,
		Password: dto.Password,
	}

	err := s.storage.Create(user)
	if err != nil {
		return ErrInternal
	}

	return nil
}

func (s *userService) GetUserID(authDTO *dto.AuthDTO) (int, error) {
	user := &models.User{
		Username: authDTO.Username,
		Password: authDTO.Password,
	}

	err := s.storage.FindByNameAndPass(user)
	if errors.Is(err, storage.ErrNotFound) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, ErrInternal
	}
	return user.ID, nil
}
