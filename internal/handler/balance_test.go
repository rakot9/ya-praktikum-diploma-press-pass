package handler

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/middleware"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
	// "github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Замените UserSummary на вашу реальную структуру, которую возвращает GetUserSummary
type mockRepo struct {
	Repository
	getUserSummaryFunc func(ctx context.Context, userID int64) (model.UserBalanceSummary, error)
}

func (m *mockRepo) GetUserSummary(ctx context.Context, userID int64) (model.UserBalanceSummary, error) {
	return m.getUserSummaryFunc(ctx, userID)
}

// errResponseWriter имитирует обрыв соединения при записи тела ответа
type errResponseWriter struct {
	header http.Header
	code   int
}

func (e *errResponseWriter) Header() http.Header {
	if e.header == nil {
		e.header = make(http.Header)
	}
	return e.header
}

func (e *errResponseWriter) WriteHeader(statusCode int) {
	e.code = statusCode
}

func (e *errResponseWriter) Write([]byte) (int, error) {
	return 0, errors.New("connection reset by peer")
}

func TestHandler_Balance(t *testing.T) {
	t.Run("успешное получение баланса (200 OK)", func(t *testing.T) {
		expectedSummary := model.UserBalanceSummary{
			// Заполните поля вашей структуры, например:
			// Current: 500.5,
			// Withdrawn: 42,
		}

		repo := &mockRepo{
			getUserSummaryFunc: func(ctx context.Context, userID int64) (model.UserBalanceSummary, error) {
				assert.Equal(t, int64(42), userID)
				return expectedSummary, nil
			},
		}

		h := &Handler{
			repo:   repo,
			logger: zap.NewNop(),
		}

		req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
		// Замените middleware.ContextWithUserID на ваш реальный способ положить userID в контекст
		ctx := middleware.SetUserToContext(req.Context(), 42)
		req = req.WithContext(ctx)

		rec := httptest.NewRecorder()
		h.Balance(rec, req)

		require.Equal(t, http.StatusOK, rec.Code)

		var actualSummary model.UserBalanceSummary
		err := json.Unmarshal(rec.Body.Bytes(), &actualSummary)
		require.NoError(t, err)
		assert.Equal(t, expectedSummary, actualSummary)
	})

	t.Run("отсутствует userID в контексте (401 Unauthorized)", func(t *testing.T) {
		h := &Handler{
			logger: zap.NewNop(),
		}

		req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
		rec := httptest.NewRecorder()

		h.Balance(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("ошибка репозитория при получении баланса (500 Internal Server Error)", func(t *testing.T) {
		core, recordedLogs := observer.New(zapcore.ErrorLevel)
		repo := &mockRepo{
			getUserSummaryFunc: func(ctx context.Context, userID int64) (model.UserBalanceSummary, error) {
				return model.UserBalanceSummary{}, errors.New("db connection failed")
			},
		}

		h := &Handler{
			repo:   repo,
			logger: zap.New(core),
		}

		req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
		ctx := middleware.SetUserToContext(req.Context(), 42)
		req = req.WithContext(ctx)

		rec := httptest.NewRecorder()
		h.Balance(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		require.Len(t, recordedLogs.All(), 1)
		assert.Contains(t, recordedLogs.All()[0].Message, "failed to get user balance summary")
	})

	t.Run("ошибка при записи ответа в ResponseWriter", func(t *testing.T) {
		core, recordedLogs := observer.New(zapcore.ErrorLevel)
		repo := &mockRepo{
			getUserSummaryFunc: func(ctx context.Context, userID int64) (model.UserBalanceSummary, error) {
				return model.UserBalanceSummary{}, nil
			},
		}

		h := &Handler{
			repo:   repo,
			logger: zap.New(core),
		}

		req := httptest.NewRequest(http.MethodGet, "/api/user/balance", nil)
		ctx := middleware.SetUserToContext(req.Context(), 42)
		req = req.WithContext(ctx)

		errWriter := &errResponseWriter{}
		h.Balance(errWriter, req)

		assert.Equal(t, http.StatusOK, errWriter.code)
		require.Len(t, recordedLogs.All(), 1)
		assert.Contains(t, recordedLogs.All()[0].Message, "failed to write balance summary response")
	})
}
