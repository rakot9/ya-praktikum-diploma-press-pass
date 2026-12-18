package model

type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type DepositRequest struct {
	Sum int64 `json:"sum"`
}

type ChargeSubscriptionRequest struct {
	Category string `json:"category"`
}

type CreateSubscriptionRequest struct {
	Category string `json:"category"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}
