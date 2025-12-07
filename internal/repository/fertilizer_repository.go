package repository

import (
	"database/sql"

	"fertirice/internal/domain"
	"fertirice/internal/functional"
)

type FertilizerRepository interface {
	FindAll() functional.Result[[]domain.Fertilizer]
	FindByID(id string) functional.Result[domain.Fertilizer]
	FindByType(fertType string) functional.Result[[]domain.Fertilizer]
	Create(fertilizer domain.Fertilizer) functional.Result[domain.Fertilizer]
	Update(fertilizer domain.Fertilizer) functional.Result[domain.Fertilizer]
	Delete(id string) functional.Result[bool]
}

type MySQLFertilizerRepository struct {
	db *sql.DB
}

func NewFertilizerRepository(db *sql.DB) FertilizerRepository {
	return &MySQLFertilizerRepository{db: db}
}


func buildSelectAllQuery() string {
	return `SELECT id, name, type, n_content, p_content, k_content, 
	        price_per_kg, description, created_at, updated_at 
	        FROM fertilizers ORDER BY name`
}

func buildSelectByIDQuery() string {
	return `SELECT id, name, type, n_content, p_content, k_content, 
	        price_per_kg, description, created_at, updated_at 
	        FROM fertilizers WHERE id = ?`
}

func buildSelectByTypeQuery() string {
	return `SELECT id, name, type, n_content, p_content, k_content, 
	        price_per_kg, description, created_at, updated_at 
	        FROM fertilizers WHERE type = ? ORDER BY name`
}

func buildInsertQuery() string {
	return `INSERT INTO fertilizers 
	        (id, name, type, n_content, p_content, k_content, price_per_kg, description) 
	        VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
}

func buildUpdateQuery() string {
	return `UPDATE fertilizers 
	        SET name = ?, type = ?, n_content = ?, p_content = ?, k_content = ?, 
	            price_per_kg = ?, description = ? 
	        WHERE id = ?`
}

func buildDeleteQuery() string {
	return "DELETE FROM fertilizers WHERE id = ?"
}


func scanFertilizer(scanner interface{ Scan(...interface{}) error }) (domain.Fertilizer, error) {
	var f domain.Fertilizer
	err := scanner.Scan(
		&f.ID, &f.Name, &f.Type, &f.NContent, &f.PContent,
		&f.KContent, &f.PricePerKg, &f.Description,
		&f.CreatedAt, &f.UpdatedAt,
	)
	return f, err
}

func scanFertilizers(rows *sql.Rows) ([]domain.Fertilizer, error) {
	fertilizers := make([]domain.Fertilizer, 0)

	for rows.Next() {
		fertilizer, err := scanFertilizer(rows)
		if err != nil {
			return nil, err
		}
		fertilizers = append(fertilizers, fertilizer)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return fertilizers, nil
}


func (r *MySQLFertilizerRepository) FindAll() functional.Result[[]domain.Fertilizer] {
	query := buildSelectAllQuery()

	rows, err := r.db.Query(query)
	if err != nil {
		return functional.NewError[[]domain.Fertilizer](err)
	}
	defer rows.Close()

	fertilizers, err := scanFertilizers(rows)
	if err != nil {
		return functional.NewError[[]domain.Fertilizer](err)
	}

	return functional.NewSuccess(fertilizers)
}

func (r *MySQLFertilizerRepository) FindByID(id string) functional.Result[domain.Fertilizer] {
	query := buildSelectByIDQuery()

	row := r.db.QueryRow(query, id)

	fertilizer, err := scanFertilizer(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return functional.NewError[domain.Fertilizer](NewNotFoundError("fertilizer not found"))
		}
		return functional.NewError[domain.Fertilizer](err)
	}

	return functional.NewSuccess(fertilizer)
}

func (r *MySQLFertilizerRepository) FindByType(fertType string) functional.Result[[]domain.Fertilizer] {
	query := buildSelectByTypeQuery()

	rows, err := r.db.Query(query, fertType)
	if err != nil {
		return functional.NewError[[]domain.Fertilizer](err)
	}
	defer rows.Close()

	fertilizers, err := scanFertilizers(rows)
	if err != nil {
		return functional.NewError[[]domain.Fertilizer](err)
	}

	return functional.NewSuccess(fertilizers)
}

func (r *MySQLFertilizerRepository) Create(fertilizer domain.Fertilizer) functional.Result[domain.Fertilizer] {
	query := buildInsertQuery()

	result := functional.NewPipeline(fertilizer).
		Then(func(f domain.Fertilizer) (domain.Fertilizer, error) {
			_, err := r.db.Exec(
				query,
				f.ID, f.Name, f.Type, f.NContent, f.PContent,
				f.KContent, f.PricePerKg, f.Description,
			)
			return f, err
		}).
		Get()

	return result
}

func (r *MySQLFertilizerRepository) Update(fertilizer domain.Fertilizer) functional.Result[domain.Fertilizer] {
	query := buildUpdateQuery()

	result := functional.NewPipeline(fertilizer).
		Then(func(f domain.Fertilizer) (domain.Fertilizer, error) {
			res, err := r.db.Exec(
				query,
				f.Name, f.Type, f.NContent, f.PContent,
				f.KContent, f.PricePerKg, f.Description, f.ID,
			)
			if err != nil {
				return f, err
			}

			affected, err := res.RowsAffected()
			if err != nil {
				return f, err
			}

			if affected == 0 {
				return f, NewNotFoundError("fertilizer not found")
			}

			return f, nil
		}).
		Get()

	return result
}

func (r *MySQLFertilizerRepository) Delete(id string) functional.Result[bool] {
	query := buildDeleteQuery()

	result, err := r.db.Exec(query, id)
	if err != nil {
		return functional.NewError[bool](err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return functional.NewError[bool](err)
	}

	if affected == 0 {
		return functional.NewError[bool](NewNotFoundError("fertilizer not found"))
	}

	return functional.NewSuccess(true)
}


type NotFoundError struct {
	message string
}

func NewNotFoundError(message string) error {
	return &NotFoundError{message: message}
}

func (e *NotFoundError) Error() string {
	return e.message
}

func IsNotFoundError(err error) bool {
	_, ok := err.(*NotFoundError)
	return ok
}


func WithTransaction[T any](db *sql.DB, fn func(*sql.Tx) (T, error)) functional.Result[T] {
	tx, err := db.Begin()
	if err != nil {
		return functional.NewError[T](err)
	}

	result, err := fn(tx)
	if err != nil {
		tx.Rollback()
		return functional.NewError[T](err)
	}

	if err := tx.Commit(); err != nil {
		return functional.NewError[T](err)
	}

	return functional.NewSuccess(result)
}

func MapRows[T any](rows *sql.Rows, mapper func(*sql.Rows) (T, error)) ([]T, error) {
	results := make([]T, 0)

	for rows.Next() {
		item, err := mapper(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, item)
	}

	return results, rows.Err()
}

func FilterFertilizers(fertilizers []domain.Fertilizer, predicate func(domain.Fertilizer) bool) []domain.Fertilizer {
	result := make([]domain.Fertilizer, 0)
	for _, f := range fertilizers {
		if predicate(f) {
			result = append(result, f)
		}
	}
	return result
}