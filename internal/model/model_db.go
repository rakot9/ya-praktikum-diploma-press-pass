package model

import (
	"time"

	"github.com/google/uuid"
)

type BalanceOperation string

const (
	BalanceOperationDeposit            BalanceOperation = "deposit"
	BalanceOperationSubscriptionCharge BalanceOperation = "subscription_charge"
	BalanceOperationRefund             BalanceOperation = "refund"
)

type User struct {
	ID           int64      `db:"id" json:"id"`
	UUID         uuid.UUID  `db:"uuid" json:"uuid"`
	Email        string     `db:"email" json:"email"`
	Password     string     `db:"password" json:"-"`
	Token        *string    `db:"token" json:"-"`
	RefreshToken *string    `db:"refresh_token" json:"-"`
	ExpiredAt    *time.Time `db:"expired_at" json:"expired_at,omitempty"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
}

type NewsCategory struct {
	ID          int64  `db:"id" json:"-"`
	Code        string `db:"code" json:"code"`
	Name        string `db:"name" json:"name"`
	Description string `db:"description" json:"description"`
	IsPaid      bool   `db:"is_paid" json:"is_paid"`
}

type News struct {
	ID          int64     `db:"id" json:"-"`
	UUID        uuid.UUID `db:"uuid" json:"uuid"`
	ShortText   string    `db:"short_text" json:"short_text"`
	Body        string    `db:"body" json:"body"`
	CategoryID  int64     `db:"category_id" json:"category_id"`
	PublishedAt time.Time `db:"published_at" json:"published_at"`
}

type Subscription struct {
	ID            int64      `db:"id" json:"id"`
	UserID        int64      `db:"user_id" json:"user_id"`
	CategoryID    int64      `db:"category_id" json:"category_id"`
	SubscribedAt  time.Time  `db:"subscribed_at" json:"subscribed_at"`
	LastChargedAt time.Time  `db:"last_charged_at" json:"last_charged_at"`
	Status        string     `db:"status" json:"status"`
	ExpiresAt     *time.Time `db:"expires_at" json:"expires_at,omitempty"`
}

type Balance struct {
	ID           int64            `db:"id" json:"id"`
	UserID       int64            `db:"user_id" json:"user_id"`
	Operation    BalanceOperation `db:"operation" json:"operation"`
	Amount       int64            `db:"amount" json:"amount"`
	BalanceAfter int64            `db:"balance_after" json:"balance_after"`
	CreatedAt    time.Time        `db:"created_at" json:"created_at"`
}

type UserBalanceSummary struct {
	Current             int64 `db:"current" json:"current"`
	Withdrawn           int64 `db:"withdrawn" json:"withdrawn"`
	Deposited           int64 `db:"deposited" json:"deposited"`
	ActiveSubscriptions int64 `db:"active_subscriptions" json:"active_subscriptions"`
}

type NewsBriefRow struct {
	UUID          string    `db:"uuid"`
	CategoryCode  string    `db:"category_code"`
	Summary       string    `db:"short_text"`
	Body          string    `db:"body"`
	PublishedAt   time.Time `db:"published_at"`
	FullAvailable bool      `db:"full_available"`
}

type NewsDetailRow struct {
	UUID            string    `db:"uuid"`
	CategoryCode    string    `db:"category_code"`
	Summary         string    `db:"short_text"`
	Body            string    `db:"body"`
	IsPaid          bool      `db:"is_paid"`
	PublishedAt     time.Time `db:"published_at"`
	HasSubscription bool      `db:"has_subscription"`
}

type ActiveSubRow struct {
	SubscriptionID int64      `db:"subscription_id"`
	CategoryCode   string     `db:"category_code"`
	Price          int64      `db:"price"`
	ExpiresAt      *time.Time `db:"expires_at"`
	LastChargedAt  *time.Time `db:"last_charged_at"`
}

type CategoryInfoRow struct {
	ID     int64  `db:"id"`
	Code   string `db:"code"`
	IsPaid bool   `db:"is_paid"`
	Price  int64  `db:"price"`
}
