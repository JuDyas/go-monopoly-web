package service

import (
	"context"

	"github.com/JuDyas/go-monopoly-web/backend/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) (int, error)
	GetByID(ctx context.Context, id int) (models.User, error)
	GetByEmail(ctx context.Context, email string) (models.User, error)
	GetByUsername(ctx context.Context, username string) (models.User, error)
	Update(ctx context.Context, id int, username, email, password, avatar *string) error
	Delete(ctx context.Context, id int) error
}
