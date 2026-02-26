package repository

import (
	"drive-auth/internal/model"
	"errors"
	"fmt"
	"log"

	uuid "github.com/satori/go.uuid"
	"gorm.io/gorm"
)

var ErrTokenNotFound = errors.New("Token Not Found")

type TokenRepository struct {
	db *gorm.DB
}

func NewTokenRepository(db *gorm.DB) *TokenRepository {
	if err := db.AutoMigrate(&model.Token{}); err != nil {
		log.Fatalf("could not auto migrate token: %v", err)
	}

	return &TokenRepository{db}
}

func (t *TokenRepository) Store(token *model.Token) error {
	tx := t.db.Create(&token)
	if tx.Error != nil {
		return fmt.Errorf("could not strore token in database: %w", tx.Error)
	}

	return nil
}

func (t *TokenRepository) GetToken(userId int, token string) (*model.Token, error) {
	var _token model.Token

	tx := t.db.Where("userId = ? AND token = ?", userId, token).First(&token)
	if tx.Error != nil {
		if errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("token is not found: %w", tx.Error)
		}

		return nil, fmt.Errorf("something went wrong founding token: %w", tx.Error)
	}

	return &_token, nil
}

func (t *TokenRepository) DeleteToken(uuid uuid.UUID, refreshToken string) error {
	var user model.User

	tx := t.db.Where("uuid = ?", uuid).First(&user)
	if tx.Error != nil {
		return fmt.Errorf("could not find user: %w", tx.Error)
	}

	var token model.Token

	tx = t.db.
		Where("user_id = ?", user.ID).
		Where("token = ?", refreshToken).
		First(&token)

	if tx.Error != nil {
		return fmt.Errorf("could not find token: %w", tx.Error)
	}

	tx = t.db.Where("id = ?", token.ID).Delete(&token)
	if tx.Error != nil {
		return fmt.Errorf("could not delete token: %w", tx.Error)
	}

	return nil
}
