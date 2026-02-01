package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"note-service/internal/handler"
	"note-service/internal/models/dto"
	"note-service/internal/service"
)

var (
	ErrEmptyLoginOrPassword = errors.New("empty login or password")
)

type Handler struct {
	us service.UserService
}

func NewHandler(us service.UserService) *Handler {
	return &Handler{us: us}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.Create(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var createDTO *dto.CreateUserDTO
	if err := json.NewDecoder(r.Body).Decode(&createDTO); err != nil {
		http.Error(w, handler.ErrInvalidRequest.Error(), http.StatusBadRequest)
		return
	}
	if createDTO.Password == "" || createDTO.Username == "" {
		http.Error(w, ErrEmptyLoginOrPassword.Error(), http.StatusBadRequest)
		return
	}

	err := h.us.Create(createDTO)
	handler.HandleServiceError(w, err)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
