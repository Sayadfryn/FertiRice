package service

import (
	"errors"
	"pemrograman_fungsional/internal/model"
	"pemrograman_fungsional/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo}
}

func (s *UserService) GetAllUsers() ([]model.User, error) {
	return s.repo.GetAll()
}

func (s *UserService) GetUserByID(id int) (*model.User, error) {
	return s.repo.GetByID(id)
}

func (s *UserService) CreateUser(user model.User) error {
    if user.Name == "" || user.Email == "" || user.Password == "" {
        return errors.New("nama, email, dan password wajib diisi")
    }

    existing, err := s.repo.GetByEmail(user.Email)
    if err != nil {
        return err
    }
    if existing != nil {
        return errors.New("email sudah terdaftar")
    }

    hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    user.Password = string(hashed)

    return s.repo.Create(user)
}

func (s *UserService) ValidateCredentials(email, password string) (*model.User, error) {
    u, err := s.repo.GetByEmail(email)
    if err != nil {
        return nil, err
    }
    if u == nil {
        return nil, errors.New("email tidak ditemukan")
    }

    if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
        return nil, errors.New("password salah")
    }

    return u, nil
}

func (s *UserService) UpdateUser(id int, user model.User) error {
	return s.repo.Update(id, user)
}

func (s *UserService) DeleteUser(id int) error {
	return s.repo.Delete(id)
}






