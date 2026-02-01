package handler

import (
	"errors"
	"net/http"
	"note-service/internal/service"
	"strconv"
)

var (
	ErrInvalidRequest = errors.New("invalid request")
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

func HandleServiceError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}

	switch {
	case errors.Is(err, service.ErrAccessDenied):
		http.Error(w, "access denied", http.StatusForbidden)
	case errors.Is(err, service.ErrInternal):
		http.Error(w, "internal error", http.StatusInternalServerError)
	case errors.Is(err, service.ErrNotFound):
		http.Error(w, "not found", http.StatusNotFound)
	default:
		http.Error(w, "unexpected error", http.StatusInternalServerError)
	}

	return true
}

func ParseLimitOffset(r *http.Request) (limit, offset int, err error) {
	q := r.URL.Query()

	// LIMIT
	if l := q.Get("limit"); l != "" {
		limit, err = strconv.Atoi(l)
		if err != nil || limit <= 0 {
			return 0, 0, errors.New("invalid limit")
		}
		if limit > maxLimit {
			limit = maxLimit
		}
	} else {
		limit = defaultLimit
	}

	// OFFSET
	if o := q.Get("offset"); o != "" {
		offset, err = strconv.Atoi(o)
		if err != nil || offset < 0 {
			return 0, 0, errors.New("invalid offset")
		}
	} else {
		offset = 0
	}

	return limit, offset, nil
}
