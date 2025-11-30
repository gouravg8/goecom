package service

import (
	"fmt"
	"time"

	"github.com/gouravg8/go-ecom/internal/models"
	"github.com/gouravg8/go-ecom/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewService(repo *repository.UserRepo) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(name, email, password string) error {

	if name == "" || email == "" || password == "" {
		return fmt.Errorf("Name, Email and password is required")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &models.User{
		Name:      name,
		Email:     email,
		Password:  string(hashed),
		CreatedAt: time.Now(),
	}

	alreadyUser, err := s.repo.FindUserByEmail(email)
	if err == nil && alreadyUser != nil {
		return fmt.Errorf("email already exits")
	}
	return s.repo.Create(user)
}

func (s *UserService) Login(email, password string) (*models.User, error) {
	user, err := s.repo.FindUserByEmail(email)
	if err != nil {
		return nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return nil, err
	}

	return user, nil
}
