package note

import (
	"encoding/json"
	"errors"
	"net/http"
	"note-service/internal/handler"
	"note-service/internal/middleware"
	"note-service/internal/models/dto"
	"note-service/internal/service"
	"strconv"
	"strings"
)

var (
	ErrInvalidTitle = errors.New("invalid title")
)

type Handler struct {
	ns service.NoteService
}

func NewHandler(ns service.NoteService) *Handler {
	return &Handler{ns: ns}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	url := strings.TrimPrefix(r.URL.Path, "/users/")
	parts := strings.Split(url, "/")

	//userID, err := strconv.Atoi(parts[0])
	//if err != nil {
	//	w.WriteHeader(http.StatusNotFound)
	//	return
	//}
	//
	authUserID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	switch len(parts) {
	case 2:
		switch parts[1] {
		case "notes":
			h.serveHTTPNotes(w, r, authUserID)
		}
	case 3:
		switch parts[1] {
		case "notes":
			noteID, err := strconv.Atoi(parts[2])
			if err != nil {
				http.Error(w, "invalid note id", http.StatusBadRequest)

				return
			}

			h.serveHTTPNote(w, r, authUserID, noteID)
		}
	default:
		w.WriteHeader(http.StatusBadRequest)
		return
	}

}

func (h *Handler) serveHTTPNotes(w http.ResponseWriter, r *http.Request, userID int) {
	switch r.Method {
	case http.MethodPost:
		h.create(w, r, userID)
	case http.MethodGet:
		h.getNotes(w, r, userID)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) serveHTTPNote(w http.ResponseWriter, r *http.Request, userID, noteID int) {
	switch r.Method {
	case http.MethodPut:
		h.update(w, r, userID, noteID)
	case http.MethodGet:
		h.getNote(w, r, userID, noteID)
	case http.MethodDelete:
		h.delete(w, r, userID, noteID)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request, userID, noteID int) {
	var updateDTO dto.UpdateNoteDTO
	if err := json.NewDecoder(r.Body).Decode(&updateDTO); err != nil {
		http.Error(w, handler.ErrInvalidRequest.Error(), http.StatusBadRequest)
		return
	}

	if updateDTO.Title == "" {
		http.Error(w, ErrInvalidTitle.Error(), http.StatusBadRequest)
		return
	}

	err := h.ns.Update(userID, noteID, &updateDTO)
	if err != nil {
		handler.HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request, userID, noteID int) {
	err := h.ns.Delete(userID, noteID)
	if err != nil {
		handler.HandleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) getNote(w http.ResponseWriter, r *http.Request, userID, noteID int) {

	note, err := h.ns.GetNote(userID, noteID)
	if err != nil {
		handler.HandleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(note)
}

func (h *Handler) getNotes(w http.ResponseWriter, r *http.Request, userID int) {
	limit, offset, err := handler.ParseLimitOffset(r)
	sort := r.URL.Query().Get("sort")

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	getDTO := dto.GetNotesDTO{
		Limit:  limit,
		Offset: offset,
		Sort:   sort,
	}

	notes, err := h.ns.GetNotes(userID, getDTO)
	if err != nil {
		handler.HandleServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request, userID int) {

	var createDTO dto.CreateNoteDTO
	if err := json.NewDecoder(r.Body).Decode(&createDTO); err != nil {
		http.Error(w, handler.ErrInvalidRequest.Error(), http.StatusBadRequest)
		return
	}
	if createDTO.Title == "" {
		http.Error(w, ErrInvalidTitle.Error(), http.StatusBadRequest)
		return
	}

	err := h.ns.Create(userID, &createDTO)
	if err != nil {
		handler.HandleServiceError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
