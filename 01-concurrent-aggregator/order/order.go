package order

import "context"

type Order struct {
	ID     string  `json:"id"`
	UserID string  `json:"user_id"`
	Cost   float64 `json:"cost"`
}

type Service interface {
	GetAll(ctx context.Context, userID string) ([]*Order, error)
}
