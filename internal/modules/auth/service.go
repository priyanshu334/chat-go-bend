package auth

import (
	"time"

	"github.com/priyanshu334/go-chat/internal/config"
	"github.com/priyanshu334/go-chat/internal/pkg/utils"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Register(email, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)

	if err != nil {
		return err

	}

	user := &User{
		Email:    email,
		Password: string(hash),
	}
	return s.repo.Create(user)
}

func (s *Service) Login(email, password string) (map[string]string, error) {
	user, err := s.repo.FindByEmail(email)

	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))

	if err != nil {
		return nil, err
	}
	accessToken, err := utils.GenerateToken(
		user.ID,
		config.Cfg.JWTSecret,
		7*24*time.Hour,
	)

	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateToken(
		user.ID,
		config.Cfg.JWTSecret,
		7*24*time.Hour,
	)
	if err != nil {
		return nil, err
	}

	return map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}, nil

}
