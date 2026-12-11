package handler

import (
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/repository"
	"go.uber.org/zap"
)

type Handler struct {
	repo         repository.DBRepository
	logger       *zap.Logger
	secureCookie bool
}

func NewHandler(repo repository.DBRepository, logger *zap.Logger, secureCookie bool) *Handler {
	return &Handler{
		repo:         repo,
		logger:       logger,
		secureCookie: secureCookie,
	}
}
