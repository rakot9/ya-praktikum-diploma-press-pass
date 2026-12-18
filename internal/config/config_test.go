package config_test

import (
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	// "go.uber.org/zap"
	// "go.uber.org/zap/zapcore"
	// "go.uber.org/zap/zaptest/observer"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

/*
	func TestInit(t *testing.T) {
		tests := []struct {
			name string // description of this test case
			// Named input parameters for target function.
			args    []string
			want    config.Config
			wantErr bool
		}{
			// TODO: Add test cases.
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				got, gotErr := config.Init(tt.args)
				if gotErr != nil {
					if !tt.wantErr {
						t.Errorf("Init() failed: %v", gotErr)
					}
					return
				}
				if tt.wantErr {
					t.Fatal("Init() succeeded unexpectedly")
				}
				// TODO: update the condition below to compare got with tt.want.
				if true {
					t.Errorf("Init() = %v, want %v", got, tt.want)
				}
			})
		}
	}
*/
func TestInit(t *testing.T) {
	// Переходим во временную директорию, чтобы локальный .env файл проекта не влиял на тесты
	tmpDir := t.TempDir()
	origDir, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tmpDir))
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
	})

	validSecretRaw := []byte("my-super-secret-key")
	validSecretB64 := base64.StdEncoding.EncodeToString(validSecretRaw)

	envSecretRaw := []byte("env-secret-key")
	envSecretB64 := base64.StdEncoding.EncodeToString(envSecretRaw)

	t.Run("значения по умолчанию", func(t *testing.T) {
		cfg, err := config.Init([]string{})

		require.NoError(t, err)
		assert.Equal(t, "localhost:8080", cfg.ServerRunAddr)
		assert.Empty(t, cfg.DBDSN)
		assert.Nil(t, cfg.CookieSecret)
	})

	t.Run("чтение параметров из переменных окружения", func(t *testing.T) {
		t.Setenv("SERVER_ADDRESS", "0.0.0.0:9090")
		t.Setenv("DATABASE_DSN", "postgres://user:pass@localhost:5432/db")
		t.Setenv("COOKIE_SIGNING_KEY", envSecretB64)

		cfg, err := config.Init([]string{})

		require.NoError(t, err)
		assert.Equal(t, "0.0.0.0:9090", cfg.ServerRunAddr)
		assert.Equal(t, "postgres://user:pass@localhost:5432/db", cfg.DBDSN)
		assert.Equal(t, envSecretRaw, cfg.CookieSecret)
	})

	t.Run("флаги переопределяют переменные окружения", func(t *testing.T) {
		t.Setenv("SERVER_ADDRESS", "0.0.0.0:9090")
		t.Setenv("DATABASE_DSN", "postgres://env_db")
		t.Setenv("COOKIE_SIGNING_KEY", envSecretB64)

		args := []string{
			"-a", "127.0.0.1:8888",
			"-d", "postgres://flag_db",
			"-CookieSecret", validSecretB64,
		}

		cfg, err := config.Init(args)

		require.NoError(t, err)
		assert.Equal(t, "127.0.0.1:8888", cfg.ServerRunAddr)
		assert.Equal(t, "postgres://flag_db", cfg.DBDSN)
		assert.Equal(t, validSecretRaw, cfg.CookieSecret)
	})

	t.Run("пустое значение флага CookieSecret не перезатирает env", func(t *testing.T) {
		t.Setenv("COOKIE_SIGNING_KEY", envSecretB64)

		cfg, err := config.Init([]string{"-CookieSecret", ""})

		require.NoError(t, err)
		assert.Equal(t, envSecretRaw, cfg.CookieSecret)
	})

	t.Run("ошибка при невалидном Base64 в переменной окружения", func(t *testing.T) {
		t.Setenv("COOKIE_SIGNING_KEY", "not-a-valid-base64!!!")

		cfg, err := config.Init([]string{})

		require.Error(t, err)
		assert.Contains(t, err.Error(), "некорректный base64 ключ")
		assert.Equal(t, config.Config{}, cfg)
	})

	t.Run("чтение из .env файла", func(t *testing.T) {
		envContent := "SERVER_ADDRESS=localhost:7777\nDATABASE_DSN=postgres://dotenv_db\n"
		err := os.WriteFile(filepath.Join(tmpDir, ".env"), []byte(envContent), 0600)
		require.NoError(t, err)

		cfg, err := config.Init([]string{})

		require.NoError(t, err)
		assert.Equal(t, "localhost:7777", cfg.ServerRunAddr)
		assert.Equal(t, "postgres://dotenv_db", cfg.DBDSN)
	})
}
