package main

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/config"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/handler"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/router"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/util/txctx"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/migrations"
	"go.uber.org/zap"
	"net/http"
	"os"
)

type application struct {
	logger *zap.Logger
	config config.Config
	txm    *txctx.TxManager
}

func main() {
	// logger
	zapLogger, _ := zap.NewProduction()
	defer zapLogger.Sync()

	// config
	configParams, err := config.Init(os.Args[1:])

	if err != nil {
		zapLogger.Error("Ошибка при загрузке конфигурации: ", zap.Error(err))
		os.Exit(1)
	}

	ctx := context.Background()

	// db
	txm := config.Parse(ctx, configParams.DBDSN, zapLogger)

	app := &application{
		logger: zapLogger,
		config: configParams,
		txm:    txm,
	}

	repo, err := repository.NewDBRepository(app.txm.GetPool())

	if err != nil {
		app.logger.Error("Ошибка при инициализации репозитория DB: ", zap.Error(err))
		os.Exit(1)
	}

	// close openned file handler
	defer func() {
		if err := repo.Close(); err != nil {
			app.logger.Error("Ошибка при закрытии файла хранилища: ", zap.Error(err))
		}
	}()

	handler := handler.NewHandler(*repo, zapLogger, true)

	// call router
	router := router.Router(handler, zapLogger, txm.GetPool(), configParams)

	if err := app.run(router); err != nil {
		app.logger.Error("Ошибка при загрузке конфигурации: ", zap.Error(err))
		os.Exit(1)
	}
}

func (app *application) init() {
	if err := migrations.Run(app.config.DBDSN); err != nil {
		app.logger.Error("Не удалось применить миграции", zap.Error(err))
	}

	app.logger.Info("Миграции актуальны, запускаем приложение...")
}

func (app *application) run(router chi.Router) error {
	return http.ListenAndServe(app.config.ServerRunAddr, router)
}
