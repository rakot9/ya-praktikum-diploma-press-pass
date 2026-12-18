// Package config отвечает за загрузку и валидацию настроек приложения.
package config

import (
	"encoding/base64"
	"flag"
	"fmt"
	"github.com/joho/godotenv"
	"os"
)

// Config хранит параметры запуска HTTP-сервера, подключения к БД и секретный ключ для получения данных из куки
type Config struct {
	ServerRunAddr string
	DBDSN         string
	CookieSecret  []byte
}

// Init инициализация структуры и получения необходимых данных из .env файла
func Init(args []string) (Config, error) {
	fs := flag.NewFlagSet("presspass", flag.ContinueOnError)

	_ = godotenv.Load()

	defaultAddr := "localhost:8080"
	if envAddr := os.Getenv("SERVER_ADDRESS"); envAddr != "" {
		defaultAddr = envAddr
	}

	defaultDBDSN := ""
	if envDBDSN := os.Getenv("DATABASE_DSN"); envDBDSN != "" {
		defaultDBDSN = envDBDSN
	}

	var config Config
	fs.StringVar(&config.ServerRunAddr, "a", defaultAddr, "Адрес запуска http-сервера")
	fs.StringVar(&config.DBDSN, "d", defaultDBDSN, "DSN подключения к БД")

	parseKey := func(val string) error {
		if val == "" {
			return nil
		}
		decoded, err := base64.StdEncoding.DecodeString(val)
		if err != nil {
			return fmt.Errorf("некорректный base64 ключ: %w", err)
		}
		config.CookieSecret = decoded
		return nil
	}

	if envKey := os.Getenv("COOKIE_SIGNING_KEY"); envKey != "" {
		if err := parseKey(envKey); err != nil {
			return Config{}, err
		}
	}

	fs.Func("CookieSecret", "Ключ подписи cookie в Base64", parseKey)

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	return config, nil
}
