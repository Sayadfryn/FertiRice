package repository

import "pemrograman_fungsional/internal/model"

type UserRepository interface {
	GetAll() ([]model.User, error)
	GetByID(id int) (*model.User, error)
	GetByEmail(email string) (*model.User, error) 
	Create(user model.User) error
	Update(id int, user model.User) error
	Delete(id int) error
}
