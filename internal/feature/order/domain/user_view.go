package domain

import (
	"context"
	"time"
)

// UserView is a projection table representing external User master data
type UserView struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// UserCreatedEvent represents the event published by the external User/Auth service
type UserCreatedEvent struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// ProjectionRepository Interface
type ProjectionRepository interface {
	UpsertUserView(ctx context.Context, userView *UserView) error
	GetUserView(ctx context.Context, id string) (*UserView, error)
}
