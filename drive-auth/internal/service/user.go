package service

import (
	"drive-auth/internal/model"
	"drive-auth/internal/repository"
	"drive-auth/internal/utils"
	"fmt"
)

type UserService struct {
	userRepository  *repository.UserRepository
	tokenRepository *repository.TokenRepository
}

func NewUserService(userRepository *repository.UserRepository, tokenRepository *repository.TokenRepository) *UserService {
	return &UserService{userRepository: userRepository, tokenRepository: tokenRepository}
}

type AuthOutput struct {
	Token        string
	RefreshToken string
}

func (u *UserService) Register(username, password string) (*AuthOutput, error) {
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("could not hash password: %w", err)
	}

	user := model.User{
		Username: username,
		Password: hashedPassword,
	}

	err = u.userRepository.Create(&user)
	if err != nil {
		return nil, fmt.Errorf("could not create user: %w", err)
	}

	return u.generateTokens(user.ID, user.Uuid.String())
}

func (u *UserService) Login(username, password string) (*AuthOutput, error) {

	user, err := u.userRepository.GetUser(username)
	if err != nil {
		return nil, fmt.Errorf("could not find user: %w", err)
	}

	isMatched := utils.CheckPasswordHash(password, user.Password)
	if !isMatched {
		return nil, fmt.Errorf("could not verify user with this password: %w", err)
	}

	return u.generateTokens(user.ID, user.Uuid.String())

}

func (u *UserService) generateTokens(userID uint, uuid string) (*AuthOutput, error) {
	accessToken, refreshToken, err := utils.GenerateTokens(uuid)
	if err != nil {
		return nil, fmt.Errorf("could not generate token: %w", err)
	}

	err = u.tokenRepository.Store(&model.Token{
		UserID: int(userID),
		Token:  refreshToken,
	})
	if err != nil {
		return nil, fmt.Errorf("could not store refresh token in db: %w", err)
	}

	return &AuthOutput{
		Token:        accessToken,
		RefreshToken: refreshToken,
	}, nil
}
