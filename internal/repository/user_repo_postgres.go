package repository

import (
    "database/sql"
    "pemrograman_fungsional/internal/model"
)

type PostgresUserRepo struct {
    DB *sql.DB
}

func (r *PostgresUserRepo) GetAll() ([]model.User, error) {
    rows, err := r.DB.Query(`SELECT id, name, email FROM users`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []model.User
    for rows.Next() {
        var u model.User
        rows.Scan(&u.ID, &u.Name, &u.Email)
        users = append(users, u)
    }
    return users, nil
}

func (r *PostgresUserRepo) Create(user model.User) error {
    _, err := r.DB.Exec(`INSERT INTO users (name, email, password) VALUES ($1, $2, $3)`,
        user.Name, user.Email, user.Password)
    return err
}
