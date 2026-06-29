package repository

import (
	"context"

	"github.com/f0bima/go-order-starter/internal/feature/order/domain"
	"gorm.io/gorm"
)

type postgresProjectionRepository struct {
	db *gorm.DB
}

func NewPostgresProjectionRepository(db *gorm.DB) domain.ProjectionRepository {
	return &postgresProjectionRepository{
		db: db,
	}
}

func (r *postgresProjectionRepository) UpsertUserView(ctx context.Context, userView *domain.UserView) error {
	return r.db.WithContext(ctx).Save(userView).Error
}

func (r *postgresProjectionRepository) GetUserView(ctx context.Context, id string) (*domain.UserView, error) {
	var userView domain.UserView
	if err := r.db.WithContext(ctx).First(&userView, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &userView, nil
}
