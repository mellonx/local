package repository

import (
	"errors"

	"github.com/mellonx/local/internal/model"
	"github.com/mellonx/local/internal/service"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, service.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Create(user *model.User) error {
	if err := r.db.Create(user).Error; err != nil {
		// Check for duplicate key violation.
		// In production, parse the actual DB error code.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return service.ErrUserExists
		}
		return err
	}
	return nil
}
