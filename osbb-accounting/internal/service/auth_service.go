package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"osbb-accounting/internal/domain"
	"osbb-accounting/internal/repository"
)

type AuthService struct {
	sessions map[string]string // token -> username
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{
		sessions: make(map[string]string),
		userRepo: userRepo,
	}
}

func (s *AuthService) Login(username, password string) string {
	user, err := s.userRepo.GetUserByUsername(username)
	if err != nil || user == nil {
		return ""
	}

	if user.Password == password {
		token := generateToken()
		s.sessions[token] = username
		return token
	}
	return ""
}

func (s *AuthService) Register(username, password string) (string, error) {
	existingUser, _ := s.userRepo.GetUserByUsername(username)
	if existingUser != nil {
		return "", fmt.Errorf("user already exists")
	}

	newUser := &domain.User{
		Username: username,
		Password: password,
	}

	if err := s.userRepo.CreateUser(newUser); err != nil {
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	// Auto-login after registration
	token := generateToken()
	s.sessions[token] = username
	return token, nil
}

func (s *AuthService) Check(token string) bool {
	_, ok := s.sessions[token]
	return ok
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
