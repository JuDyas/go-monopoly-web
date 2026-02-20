package service

import (
	"context"
	"fmt"
	"net/mail"

	"github.com/JuDyas/go-monopoly-web/backend/internal/auth"
	"github.com/JuDyas/go-monopoly-web/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo      UserRepository
	jwtManger *auth.JwtManager
}

func NewUserService(repo UserRepository, jwtManager *auth.JwtManager) *UserService {
	return &UserService{
		repo:      repo,
		jwtManger: jwtManager,
	}
}

func (s *UserService) Login(ctx context.Context, identifier, password string) (string, error) {
	var (
		user models.User
		err  error
	)

	if s.isEmail(identifier) {
		user, err = s.repo.GetByEmail(ctx, identifier)
		if err != nil {
			return "", ErrUserDataNotFound
		}
	} else {
		user, err = s.repo.GetByUsername(ctx, identifier)
		if err != nil {
			return "", ErrUserDataNotFound
		}
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := s.jwtManger.Generate(user.ID, user.Username)
	if err != nil {
		return "", auth.ErrFailedToGenerateToken
	}

	return token, nil
}

func (s *UserService) isEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

func (s *UserService) Register(ctx context.Context, username, email, password string) (*models.User, string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", ErrFailedToHashPassword
	}

	user := models.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
	}

	id, err := s.repo.Create(ctx, &user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create user: %w", err)
	}

	user, err = s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, "", err
	}

	token, err := s.jwtManger.Generate(id, username)
	if err != nil {
		//TODO: log error
		return nil, "", auth.ErrFailedToGenerateToken
	}

	return &user, token, nil
}

func (s *UserService) GetProfile(ctx context.Context, id int) (*models.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	user, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, ErrUserDataNotFound
	}

	return &user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, id int, username, email, avatar *string) (*models.User, error) {
	err := s.repo.Update(ctx, id, username, email, nil, avatar)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *UserService) ChangePassword(ctx context.Context, id int, oldPassword, newPassword string) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword))
	if err != nil {
		return ErrInvalidCredentials
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return ErrFailedToHashPassword
	}

	strPassword := string(hashedPassword)

	err = s.repo.Update(ctx, id, nil, nil, &strPassword, nil)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) Delete(ctx context.Context, id int) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}
