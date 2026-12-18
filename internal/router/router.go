package router

import (
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/config"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/handler"
	ppMiddleware "github.com/rakot9/ya-praktikum-diploma-press-pass/internal/middleware"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository"
	"go.uber.org/zap"
)

func Router(h *handler.Handler, logger *zap.Logger, pool *pgxpool.Pool, config config.Config) chi.Router {
	r := chi.NewRouter()

	r.Use(chiMiddleware.StripSlashes)

	// attach middleware
	r.Use(ppMiddleware.EnsureUserCookieMiddleware(logger, config.CookieSecret))
	r.Use(ppMiddleware.ZapLogger(logger))
	r.Use(ppMiddleware.GzipMiddleware)

	userRepo, _ := repository.NewDBRepository(pool)

	authMW := ppMiddleware.Auth(userRepo, logger)
	optionalAuthMW := ppMiddleware.OptionalAuth(userRepo, logger)

	// /api/user/*
	r.Post("/api/user/login", h.Login)
	r.Post("/api/user/register", h.Register)
	r.Post("/api/user/refresh", h.Refresh)

	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Post("/api/user/subscription/charge", h.Charge)
	})

	r.Group(func(r chi.Router) {
		r.Use(authMW)
		r.Get("/api/user/balance", h.Balance)
		r.Post("/api/user/balance/deposit", h.Deposit)
	})

	// /api/categories
	r.Get("/api/categories", h.NewsCatoriesList)

	// /api/news
	r.Get("/api/news/brief", h.GetBrief)
	r.Get("/api/news/{id}", h.GetByID)

	// /api/subscriptions/*
	r.Group(func(r chi.Router) {
		r.Use(optionalAuthMW)
		r.Post("/api/subscriptions", h.CreateSubscription)
	})

	return r
}
