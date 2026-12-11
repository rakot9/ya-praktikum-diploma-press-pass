package model

import (
	"github.com/google/uuid"
	"time"
)

type SubscriptionStatus string

const (
	SubscriptionStatusActive         SubscriptionStatus = "ACTIVE"
	SubscriptionStatusSuspended      SubscriptionStatus = "SUSPENDED"
	SubscriptionStatusPendingPayment SubscriptionStatus = "PENDING_PAYMENT"
)

type RegisterResponse struct {
	UUID      uuid.UUID `json:"uuid"`
	Login     string    `json:"login"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginResponse struct {
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiredAt    time.Time `json:"expired_at"`
}

type NewsDetail struct {
	ID          string    `json:"id"`
	Category    string    `json:"category"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	IsPaid      bool      `json:"is_paid"`
	PublishedAt time.Time `json:"published_at"`
}

type NewsBrief struct {
	ID            string    `json:"id"`
	Category      string    `json:"category"`
	Title         string    `json:"title"`
	Brief         string    `json:"brief"`
	PublishedAt   time.Time `json:"published_at"`
	FullAvailable bool      `json:"full_available"`
}

type ChargedSubscriptionItem struct {
	Category string             `json:"category"`
	Sum      int64              `json:"sum"`
	Status   SubscriptionStatus `json:"status"`
}

type ChargeSubscriptionsResult struct {
	Charged        []ChargedSubscriptionItem `json:"charged"`
	TotalCharged   int64                     `json:"total_charged"`
	CurrentBalance int64                     `json:"current_balance"`
}

type CreateSubscriptionResponse struct {
	Category         string             `json:"category"`
	Status           SubscriptionStatus `json:"status"`
	SubscriptionCost int64              `json:"subscription_cost"`
	NextChargeAt     time.Time          `json:"next_charge_at"`
}
