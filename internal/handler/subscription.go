package handler

import (
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/middleware"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository"
	"go.uber.org/zap"
	"io"
	"net/http"
	"strings"
	"time"
)

const anonSessionCookieName = "anon_session_id"

func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req model.CreateSubscriptionRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	category := strings.TrimSpace(req.Category)
	if category == "" {
		http.Error(w, "category is required", http.StatusBadRequest)
		return
	}

	var (
		userID    *int64
		sessionID *uuid.UUID
	)

	if uid, ok := middleware.UserIDFromContext(r.Context()); ok {
		userID = &uid
	} else {
		sid, isNew := h.getOrCreateAnonSession(r)
		sessionID = &sid
		if isNew {
			http.SetCookie(w, &http.Cookie{
				Name:     anonSessionCookieName,
				Value:    sid.String(),
				Path:     "/",
				Expires:  time.Now().Add(30 * 24 * time.Hour),
				HttpOnly: true,
				Secure:   h.secureCookie,
				SameSite: http.SameSiteLaxMode,
			})
		}
	}

	resp, err := h.repo.CreateSubscription(r.Context(), category, userID, sessionID)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrCategoryNotFound):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, repository.ErrSubscriptionAlreadyPaid):
			http.Error(w, err.Error(), http.StatusConflict)
		case errors.Is(err, repository.ErrUserNotFound):
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		default:
			h.logger.Error("failed to create subscription", zap.String("category", category), zap.Error(err))
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}

	data, err := json.Marshal(resp)
	if err != nil {
		h.logger.Error("failed to marshal create subscription response", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write create subscription response", zap.Error(err))
	}
}

func (h *Handler) Charge(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Тело может быть пустым (списать все активные подписки) или содержать {"category": "..."}
	var req model.ChargeSubscriptionRequest
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "invalid json payload", http.StatusBadRequest)
			return
		}
	}

	res, err := h.repo.ChargeMonthly(r.Context(), userID, req.Category)
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserNotFound):
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		case errors.Is(err, repository.ErrNoActiveSubscriptions):
			http.Error(w, err.Error(), http.StatusNotFound)
		case errors.Is(err, repository.ErrAlreadyChargedThisMonth):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			h.logger.Error("failed to charge subscriptions", zap.Int64("user_id", userID), zap.Error(err))
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}
		return
	}

	data, err := json.Marshal(res)
	if err != nil {
		h.logger.Error("failed to marshal charge response", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	//w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write charge response", zap.Error(err))
	}
}

func (h *Handler) getOrCreateAnonSession(r *http.Request) (uuid.UUID, bool) {
	if c, err := r.Cookie(anonSessionCookieName); err == nil && c.Value != "" {
		if parsed, err := uuid.Parse(c.Value); err == nil {
			return parsed, false
		}
	}
	return uuid.New(), true
}
