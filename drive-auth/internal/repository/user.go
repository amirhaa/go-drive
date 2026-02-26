package repository

import (
	"drive-auth/internal/model"
	"errors"
	"fmt"
	"log"

	uuid "github.com/satori/go.uuid"

	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("User Not Found")

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("could not auto migrate token: %v", err)
	}

	return &UserRepository{db}
}

func (u *UserRepository) Create(user *model.User) error {
	user.Uuid = uuid.NewV4()

	tx := u.db.Create(user)
	if tx.Error != nil {
		return fmt.Errorf("could not create user: %w", tx.Error)
	}

	return nil
}

func (u *UserRepository) GetUser(username string) (*model.User, error) {
	var user model.User

	tx := u.db.Where("username = ?", username).Find(&user)
	if tx.Error != nil {
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("could not find user: %w", ErrUserNotFound)
		}

		return nil, fmt.Errorf("something went wrong finding user with username: %w", tx.Error)
	}

	return &user, nil
}
