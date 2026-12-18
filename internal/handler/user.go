package handler

import (
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository"
	"go.uber.org/zap"
)

const (
	accessTokenTTL  = 15 * time.Minute
	refreshTokenTTL = 7 * 24 * time.Hour
)

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // ограничение тела до 1 МБ
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req model.RegisterRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	login := strings.TrimSpace(req.Login)
	if login == "" || req.Password == "" {
		http.Error(w, "login and password are required", http.StatusBadRequest)
		return
	}

	if _, err := mail.ParseAddress(login); err != nil {
		http.Error(w, "login must be a valid email address", http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 || len(req.Password) > 72 {
		http.Error(w, "password length must be between 8 and 72 characters", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("failed to hash password", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	user, err := h.repo.Create(r.Context(), login, string(hash))
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			http.Error(w, "user with this login already exists", http.StatusConflict)
			return
		}
		h.logger.Error("failed to register user", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	resp := model.RegisterResponse{
		UUID:      user.UUID,
		Login:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		h.logger.Error("failed to marshal register response", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write register response", zap.Error(err))
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req model.LoginRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json payload", http.StatusBadRequest)
		return
	}

	login := strings.TrimSpace(req.Login)
	if login == "" || req.Password == "" {
		http.Error(w, "login and password are required", http.StatusBadRequest)
		return
	}

	user, err := h.repo.GetByEmail(r.Context(), login)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			http.Error(w, "invalid login or password", http.StatusUnauthorized)
			return
		}
		h.logger.Error("failed to get user by login", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		http.Error(w, "invalid login or password", http.StatusUnauthorized)
		return
	}

	accessToken, err := generateToken(32)
	if err != nil {
		h.logger.Error("failed to generate access token", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	refreshToken, err := generateToken(32)
	if err != nil {
		h.logger.Error("failed to generate refresh token", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	now := time.Now().UTC()
	accessExpiredAt := now.Add(accessTokenTTL)
	refreshExpiredAt := now.Add(refreshTokenTTL)

	// В колонку users.expired_at записываем срок жизни сессии (refresh_token)
	if err := h.repo.UpdateTokens(r.Context(), user.ID, accessToken, refreshToken, refreshExpiredAt); err != nil {
		h.logger.Error("failed to save user tokens", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// Передача через заголовок Authorization
	w.Header().Set("Authorization", "Bearer "+accessToken)

	// Передача через HttpOnly cookies
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		Expires:  accessExpiredAt,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/user",
		Expires:  refreshExpiredAt,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteStrictMode,
	})

	resp := model.LoginResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
		ExpiredAt:    accessExpiredAt,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		h.logger.Error("failed to marshal login response", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	//w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write login response", zap.Error(err))
	}
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshToken := h.extractRefreshToken(r)
	if refreshToken == "" {
		http.Error(w, "refresh_token is required", http.StatusUnauthorized)
		return
	}

	newAccessToken, err := generateToken(32)
	if err != nil {
		h.logger.Error("failed to generate access token", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	newRefreshToken, err := generateToken(32)
	if err != nil {
		h.logger.Error("failed to generate refresh token", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	now := time.Now().UTC()
	accessExpiredAt := now.Add(accessTokenTTL)
	refreshExpiredAt := now.Add(refreshTokenTTL)

	err = h.repo.RefreshTokens(r.Context(), refreshToken, newAccessToken, newRefreshToken, refreshExpiredAt)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidRefreshToken) {
			http.Error(w, "invalid or expired refresh token", http.StatusUnauthorized)
			return
		}
		h.logger.Error("failed to rotate tokens", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	// Передача нового access-токена через заголовок Authorization
	w.Header().Set("Authorization", "Bearer "+newAccessToken)

	// Обновление HttpOnly cookies
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    newAccessToken,
		Path:     "/",
		Expires:  accessExpiredAt,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    newRefreshToken,
		Path:     "/api/user",
		Expires:  refreshExpiredAt,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteStrictMode,
	})

	resp := model.LoginResponse{
		Token:        newAccessToken,
		RefreshToken: newRefreshToken,
		ExpiredAt:    accessExpiredAt,
	}

	data, err := json.Marshal(resp)
	if err != nil {
		h.logger.Error("failed to marshal refresh response", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write refresh response", zap.Error(err))
	}
}

func (h *Handler) extractRefreshToken(r *http.Request) string {
	// 1. Пробуем прочитать из cookie refresh_token
	if c, err := r.Cookie("refresh_token"); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}

	// 2. Пробуем прочитать из JSON-тела {"refresh_token": "..."}
	if r.Body != nil {
		defer r.Body.Close()
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err == nil && len(body) > 0 {
			var req model.RefreshRequest
			if err := json.Unmarshal(body, &req); err == nil && strings.TrimSpace(req.RefreshToken) != "" {
				return strings.TrimSpace(req.RefreshToken)
			}
		}
	}

	return ""
}
