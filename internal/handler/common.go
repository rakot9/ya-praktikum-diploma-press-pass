package handler

import (
	"context"
	"github.com/google/uuid"
	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
	"go.uber.org/zap"
	"time"
)

type Repository interface {
	GetLastByUserID(ctx context.Context, userID int64) (model.Balance, error)
	GetUserSummary(ctx context.Context, userID int64) (model.UserBalanceSummary, error)
	Deposit(ctx context.Context, userID, amount int64) (model.Balance, error)

	List(ctx context.Context) ([]model.NewsCategory, error)

	GetBrief(ctx context.Context, categoryCode, newsID string, userID *int64) (model.NewsBrief, error)
	GetByID(ctx context.Context, newsID string, userID *int64) (model.NewsDetail, error)

	ChargeMonthly(ctx context.Context, userID int64, categoryFilter string) (model.ChargeSubscriptionsResult, error)
	CreateSubscription(ctx context.Context, categoryCode string, userID *int64, sessionID *uuid.UUID) (model.CreateSubscriptionResponse, error)

	Create(ctx context.Context, email, passwordHash string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	UpdateTokens(ctx context.Context, userID int64, token, refreshToken string, expiredAt time.Time) error
	GetByToken(ctx context.Context, token string) (model.User, error)
	RefreshTokens(ctx context.Context, oldRefreshToken, newToken, newRefreshToken string, newExpiredAt time.Time) error
}

type Handler struct {
	//repo         repository.DBRepository
	repo         Repository
	logger       *zap.Logger
	secureCookie bool
}

func NewHandler(repo Repository, logger *zap.Logger, secureCookie bool) *Handler {
	return &Handler{
		repo:         repo,
		logger:       logger,
		secureCookie: secureCookie,
	}
}
