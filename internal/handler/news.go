package handler

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/middleware"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository"
	"go.uber.org/zap"
	"net/http"
)

func (h *Handler) GetBrief(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	category := query.Get("category")
	newsID := query.Get("id")

	if category == "" && newsID == "" {
		http.Error(w, "query parameter category or id is required", http.StatusBadRequest)
		return
	}

	var userID *int64
	if id, ok := middleware.UserIDFromContext(r.Context()); ok {
		userID = &id
	}

	brief, err := h.repo.GetBrief(r.Context(), category, newsID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrMissingNewsFilter):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, repository.ErrNewsNotFound):
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		default:
			h.logger.Error("failed to get news brief", zap.String("category", category), zap.String("id", newsID), zap.Error(err))
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}

	data, err := json.Marshal(brief)
	if err != nil {
		h.logger.Error("failed to marshal news brief", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	//w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write news brief response", zap.Error(err))
	}
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	newsID := r.PathValue("id")
	if newsID == "" {
		newsID = chi.URLParam(r, "id")
	}

	if newsID == "" {
		http.Error(w, "news id is required", http.StatusBadRequest)
		return
	}

	var userID *int64
	if id, ok := middleware.UserIDFromContext(r.Context()); ok {
		userID = &id
	}

	news, err := h.repo.GetByID(r.Context(), newsID, userID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrNewsNotFound):
			http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		case errors.Is(err, repository.ErrAuthRequired):
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		case errors.Is(err, repository.ErrSubscriptionRequired):
			http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		default:
			h.logger.Error("failed to get news by id", zap.String("id", newsID), zap.Error(err))
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}

	data, err := json.Marshal(news)
	if err != nil {
		h.logger.Error("failed to marshal news detail response", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	//w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write news detail response", zap.Error(err))
	}
}
