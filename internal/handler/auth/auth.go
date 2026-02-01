package auth

import (
	"encoding/json"
	"errors"
	"net/http"
	"note-service/internal/handler"
	"note-service/internal/models/dto"
	"note-service/internal/service"
)

var (
	ErrInvalidLoginOrPassword = errors.New("invalid login or password")
)

type Handler struct {
	us service.UserService
	as service.AuthService
}

func NewHandler(us service.UserService, as service.AuthService) *Handler {
	return &Handler{
		us: us,
		as: as,
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var authDTO dto.AuthDTO
	err := json.NewDecoder(r.Body).Decode(&authDTO)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if authDTO.Password == "" || authDTO.Username == "" {
		http.Error(w, ErrInvalidLoginOrPassword.Error(), http.StatusBadRequest)
		return
	}

	userID, err := h.us.GetUserID(&authDTO)
	if err != nil {
		handler.HandleServiceError(w, err)
		return
	}

	token, err := h.as.GenerateToken(userID)
	if err != nil {
		handler.HandleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
