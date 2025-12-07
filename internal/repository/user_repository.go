package repository

import (
	"database/sql"

	"fertirice/internal/domain"
	"fertirice/internal/functional"
)

type UserRepository interface {
	Create(user domain.User) error
	FindByID(id string) (domain.User, error)
	FindByEmail(email string) (domain.User, error)
	Update(user domain.User) error
	ExistsByEmail(email string) bool
}

type MySQLUserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &MySQLUserRepository{db: db}
}


func buildSelectUserByIDQuery() string {
	return `SELECT id, username, email, password, created_at, updated_at 
	        FROM users WHERE id = ?`
}

func buildSelectUserByEmailQuery() string {
	return `SELECT id, username, email, password, created_at, updated_at 
	        FROM users WHERE email = ?`
}

func buildInsertUserQuery() string {
	return `INSERT INTO users (id, username, email, password) VALUES (?, ?, ?, ?)`
}

func buildUpdateUserQuery() string {
	return `UPDATE users SET username = ?, email = ? WHERE id = ?`
}

func buildExistsByEmailQuery() string {
	return `SELECT COUNT(*) FROM users WHERE email = ?`
}


func scanUser(scanner interface{ Scan(...interface{}) error }) (domain.User, error) {
	var user domain.User
	err := scanner.Scan(
		&user.ID, &user.Username, &user.Email, &user.Password,
		&user.CreatedAt, &user.UpdatedAt,
	)
	return user, err
}


func (r *MySQLUserRepository) Create(user domain.User) error {
	query := buildInsertUserQuery()

	result := functional.NewPipeline(user).
		Then(func(u domain.User) (domain.User, error) {
			_, err := r.db.Exec(query, u.ID, u.Username, u.Email, u.Password)
			return u, err
		}).
		Get()

	return result.Error
}

func (r *MySQLUserRepository) FindByID(id string) (domain.User, error) {
	query := buildSelectUserByIDQuery()
	row := r.db.QueryRow(query, id)

	user, err := scanUser(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, NewNotFoundError("user not found")
		}
		return domain.User{}, err
	}

	return user, nil
}

func (r *MySQLUserRepository) FindByEmail(email string) (domain.User, error) {
	query := buildSelectUserByEmailQuery()
	row := r.db.QueryRow(query, email)

	user, err := scanUser(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return domain.User{}, NewNotFoundError("user not found")
		}
		return domain.User{}, err
	}

	return user, nil
}

func (r *MySQLUserRepository) Update(user domain.User) error {
	query := buildUpdateUserQuery()

	result := functional.NewPipeline(user).
		Then(func(u domain.User) (domain.User, error) {
			res, err := r.db.Exec(query, u.Username, u.Email, u.ID)
			if err != nil {
				return u, err
			}

			affected, err := res.RowsAffected()
			if err != nil {
				return u, err
			}

			if affected == 0 {
				return u, NewNotFoundError("user not found")
			}

			return u, nil
		}).
		Get()

	return result.Error
}

func (r *MySQLUserRepository) ExistsByEmail(email string) bool {
	query := buildExistsByEmailQuery()

	var count int
	err := r.db.QueryRow(query, email).Scan(&count)
	if err != nil {
		return false
	}

	return count > 0
}