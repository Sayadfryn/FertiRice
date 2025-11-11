package repository

import (
	"database/sql"
	"pemrograman_fungsional/internal/model"
)

type MySQLUserRepo struct {
	DB *sql.DB
}

func (r *MySQLUserRepo) GetAll() ([]model.User, error) {
	rows, err := r.DB.Query("SELECT id, name, email, password, created_at FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *MySQLUserRepo) GetByID(id int) (*model.User, error) {
	row := r.DB.QueryRow("SELECT id, name, email, password, created_at FROM users WHERE id = ?", id)
	var u model.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *MySQLUserRepo) GetByEmail(email string) (*model.User, error) {
    row := r.DB.QueryRow("SELECT id, name, email, password, created_at FROM users WHERE email = ?", email)
    var u model.User
    err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Password, &u.CreatedAt)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    return &u, nil
}


func (r *MySQLUserRepo) Create(user model.User) error {
	_, err := r.DB.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", user.Name, user.Email, user.Password)
	return err
}

func (r *MySQLUserRepo) Update(id int, user model.User) error {
	_, err := r.DB.Exec("UPDATE users SET name=?, email=?, password=? WHERE id=?", user.Name, user.Email, user.Password, id)
	return err
}

func (r *MySQLUserRepo) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM users WHERE id=?", id)
	return err
}


