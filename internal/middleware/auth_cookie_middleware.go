package middleware

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/util/ctxkey"
	"go.uber.org/zap"
)

const cookieName = "user_id"

var ErrInvalidCookie = errors.New("невалидная подпись или формат cookie")
var ErrEmptyUserID = errors.New("cookie не содержит ID пользователя")

// generateUID генерирует криптографически стойкий уникальный ID (16 байт в hex)
func generateUID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// signValue создает подписанную строку в формате Base64(HMAC + Value)
func signValue(value string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(value))
	signature := mac.Sum(nil) // 32 байта

	// Объединяем подпись и само значение
	raw := append(signature, []byte(value)...)
	return base64.URLEncoding.EncodeToString(raw)
}

// verifyAndExtract проверяет подпись и возвращает исходное значение
func verifyAndExtract(signedValue string, secret []byte) (string, error) {
	raw, err := base64.URLEncoding.DecodeString(signedValue)
	if err != nil {
		return "", ErrInvalidCookie
	}

	signature := raw[:sha256.Size]
	value := string(raw[sha256.Size:])

	// Вычисляем ожидаемую подпись
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(value))
	expectedSignature := mac.Sum(nil)

	// Используем hmac.Equal для защиты от Timing Attacks
	if !hmac.Equal(signature, expectedSignature) {
		return "", ErrInvalidCookie
	}

	// Подпись верна, но проверяем, не пустой ли сам ID
	if strings.TrimSpace(value) == "" {
		return "", ErrEmptyUserID
	}

	// Длина SHA-256 подписи всегда 32 байта
	if len(raw) <= sha256.Size {
		return "", ErrInvalidCookie
	}

	return value, nil
}

// EnsureUserCookieMiddleware проверяет куку, и если её нет или она подделана — выдает новую
func EnsureUserCookieMiddleware(logger *zap.Logger, secretKey []byte) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var userUUID string
			var needNewCookie bool

			cookie, err := r.Cookie(cookieName)
			if err != nil {
				needNewCookie = true
			} else {
				// Кука есть, проверяем подпись
				extractedID, err := verifyAndExtract(cookie.Value, secretKey)
				if err != nil {
					// Если кука есть, подпись верна, но ID пустой — отдаем 401
					if errors.Is(err, ErrEmptyUserID) {
						http.Error(w, "Unauthorized: cookie does not contain user ID", http.StatusUnauthorized)
						return
					}
					// В остальных случаях (неверная подпись, битый base64) перевыпускаем куку
					needNewCookie = true
				} else {
					userUUID = extractedID
				}

				logger.Info("ZAP: Found user in cookie",
					zap.String("uuid", userUUID),
				)
			}

			// Если куки не было или она не прошла проверку
			if needNewCookie {
				newUserUUID := uuid.New().String()
				userUUID = newUserUUID

				http.SetCookie(w, &http.Cookie{
					Name:     cookieName,
					Value:    signValue(newUserUUID, secretKey),
					Path:     "/",
					MaxAge:   86400 * 30, // 30 дней
					HttpOnly: true,
					Secure:   false, // В продакшене с HTTPS обязательно ставьте true!
					SameSite: http.SameSiteLaxMode,
				})
			}

			// Кладем валидный ID в контекст, чтобы хендлеры могли им пользоваться
			ctx := ctxkey.SetUserID(r.Context(), userUUID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
