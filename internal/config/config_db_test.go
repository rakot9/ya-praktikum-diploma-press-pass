package config_test

import (
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/config"
	// "github.com/rakot9/ya-praktikum-diploma-press-pass/internal/util/txctx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"testing"
)

func TestParse(t *testing.T) {

	t.Run("успешное создание TxManager с валидным DSN", func(t *testing.T) {
		core, recordedLogs := observer.New(zapcore.ErrorLevel)
		logger := zap.New(core)
		ctx := t.Context()

		validDSN := "postgres://user:password@localhost:5432/testdb?sslmode=disable"

		txManager := config.Parse(ctx, validDSN, logger)

		require.NotNil(t, txManager)
		assert.Empty(t, recordedLogs.All(), "не должно быть ошибок в логах при валидном DSN")
	})

	t.Run("логирование ошибки при невалидном DSN", func(t *testing.T) {
		core, recordedLogs := observer.New(zapcore.ErrorLevel)
		logger := zap.New(core)
		ctx := t.Context()

		invalidDSN := "invalid://dsn_format_%"

		txManager := config.Parse(ctx, invalidDSN, logger)

		// Функция всё равно возвращает инстанс TxManager (с pool == nil)
		require.NotNil(t, txManager)

		// Проверяем, что ошибка была залогирована
		logs := recordedLogs.All()
		require.Len(t, logs, 1, "ожидалась одна запись об ошибке в логах")
		assert.Contains(t, logs[0].Message, "Не удалось создать пул соединений")
	})
}
