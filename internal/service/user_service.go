package service

import (
	"errors"
	"time"

	"fertirice/internal/domain"
	"fertirice/internal/jwt"
	"fertirice/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(username, email, password string) domain.Result[domain.User] {
	if err := validateRegistration(username, email, password); err != nil {
		return domain.NewError[domain.User](err)
	}

	if s.repo.ExistsByEmail(email) {
		return domain.NewError[domain.User](errors.New("email already registered"))
	}

	hashedPassword, err := hashPassword(password)
	if err != nil {
		return domain.NewError[domain.User](err)
	}

	user := createUser(username, email, hashedPassword)

	if err := s.repo.Create(user); err != nil {
		return domain.NewError[domain.User](err)
	}

	return domain.NewSuccess(user)
}

func (s *UserService) Login(email, password string) domain.Result[map[string]interface{}] {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return domain.NewError[map[string]interface{}](errors.New("invalid credentials"))
	}

	if !verifyPassword(user.Password, password) {
		return domain.NewError[map[string]interface{}](errors.New("invalid credentials"))
	}

	token, err := jwt.GenerateToken(user.ID, user.Username, "fertirice-secret-key-2025")
	if err != nil {
		return domain.NewError[map[string]interface{}](err)
	}

	data := map[string]interface{}{
		"user":  sanitizeUser(user),
		"token": token,
	}

	return domain.NewSuccess(data)
}

func (s *UserService) GetUser(id string) domain.Result[domain.User] {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return domain.NewError[domain.User](err)
	}
	return domain.NewSuccess(user)
}

func (s *UserService) UpdateUser(id string, updates map[string]interface{}) domain.Result[domain.User] {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return domain.NewError[domain.User](err)
	}

	updatedUser := applyUpdates(user, updates)

	if err := s.repo.Update(updatedUser); err != nil {
		return domain.NewError[domain.User](err)
	}

	return domain.NewSuccess(updatedUser)
}


func validateRegistration(username, email, password string) error {
	validators := []func() error{
		func() error { return validateNotEmpty(username, "username") },
		func() error { return validateNotEmpty(email, "email") },
		func() error { return validateNotEmpty(password, "password") },
		func() error { return validateMinLength(password, 6, "password") },
	}

	for _, validate := range validators {
		if err := validate(); err != nil {
			return err
		}
	}
	return nil
}

func validateNotEmpty(value, field string) error {
	if value == "" {
		return errors.New(field + " is required")
	}
	return nil
}

func validateMinLength(value string, min int, field string) error {
	if len(value) < min {
		return errors.New(field + " must be at least 6 characters")
	}
	return nil
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func verifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func createUser(username, email, hashedPassword string) domain.User {
	return domain.User{
		ID:        generateUserID(),
		Username:  username,
		Email:     email,
		Password:  hashedPassword,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func generateUserID() string {
	return "USR-" + time.Now().Format("20060102150405")
}

func sanitizeUser(user domain.User) domain.User {
	return domain.User{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func applyUpdates(user domain.User, updates map[string]interface{}) domain.User {
	newUser := user

	if username, ok := updates["username"].(string); ok {
		newUser.Username = username
	}
	if email, ok := updates["email"].(string); ok {
		newUser.Email = email
	}

	newUser.UpdatedAt = time.Now()
	return newUser
}