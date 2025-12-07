package repository

import (
	"database/sql"

	"fertirice/internal/domain"
	"fertirice/internal/functional"
)

// RecommendationRepository - Interface
type RecommendationRepository interface {
	Create(rec domain.Recommendation) functional.Result[domain.Recommendation]
	FindByID(id string) functional.Result[domain.Recommendation]
	FindByUserID(userID string) functional.Result[[]domain.Recommendation]
	FindLatestByUser(userID string, limit int) functional.Result[[]domain.Recommendation]
	Delete(id string) functional.Result[bool]
}

// MySQLRecommendationRepository - MySQL implementation
type MySQLRecommendationRepository struct {
	db *sql.DB
}

// NewRecommendationRepository - Constructor
func NewRecommendationRepository(db *sql.DB) RecommendationRepository {
	return &MySQLRecommendationRepository{db: db}
}

// ============ PURE QUERY BUILDERS ============

func buildInsertRecommendationQuery() string {
	return `INSERT INTO recommendations 
	        (id, user_id, variety_name, land_area, 
	         soil_ph, soil_nitrogen, soil_phosphorus, soil_potassium, 
	         soil_c_organik, soil_temperature, soil_humidity,
	         variety_n_requirement, variety_p_requirement, variety_k_requirement, 
	         variety_growth_duration, total_cost, soil_analysis) 
	        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
}

func buildInsertFertilizerQuery() string {
	return `INSERT INTO recommendation_fertilizers 
	        (recommendation_id, fertilizer_name, dose_per_ha, total_dose, 
	         cost, n_content, p_content, k_content) 
	        VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
}

func buildInsertScheduleQuery() string {
	return `INSERT INTO application_schedules 
	        (recommendation_id, phase, days_after, n_percent, p_percent, k_percent, description) 
	        VALUES (?, ?, ?, ?, ?, ?, ?)`
}

func buildSelectRecommendationByIDQuery() string {
	return `SELECT id, user_id, variety_name, land_area,
	        soil_ph, soil_nitrogen, soil_phosphorus, soil_potassium,
	        soil_c_organik, soil_temperature, soil_humidity,
	        variety_n_requirement, variety_p_requirement, variety_k_requirement,
	        variety_growth_duration, total_cost, soil_analysis, created_at, updated_at
	        FROM recommendations WHERE id = ?`
}

func buildSelectRecommendationsByUserIDQuery() string {
	return `SELECT id, user_id, variety_name, land_area,
	        soil_ph, soil_nitrogen, soil_phosphorus, soil_potassium,
	        soil_c_organik, soil_temperature, soil_humidity,
	        variety_n_requirement, variety_p_requirement, variety_k_requirement,
	        variety_growth_duration, total_cost, soil_analysis, created_at, updated_at
	        FROM recommendations WHERE user_id = ? ORDER BY created_at DESC`
}

func buildSelectRecommendationFertilizersQuery() string {
	return `SELECT fertilizer_name, dose_per_ha, total_dose, cost, 
	        n_content, p_content, k_content 
	        FROM recommendation_fertilizers WHERE recommendation_id = ?`
}

func buildSelectRecommendationSchedulesQuery() string {
	return `SELECT phase, days_after, n_percent, p_percent, k_percent, description 
	        FROM application_schedules WHERE recommendation_id = ? ORDER BY days_after`
}

// ============ PURE MAPPERS ============

func scanRecommendation(scanner interface{ Scan(...interface{}) error }) (domain.Recommendation, error) {
	var rec domain.Recommendation
	var soil domain.SoilData
	var variety domain.VarietyRequirements

	err := scanner.Scan(
		&rec.ID, &rec.UserID, &rec.VarietyName, &rec.LandArea,
		&soil.PH, &soil.Nitrogen, &soil.Phosphorus, &soil.Potassium,
		&soil.COrganik, &soil.Temperature, &soil.Humidity,
		&variety.NRequirement, &variety.PRequirement, &variety.KRequirement,
		&variety.GrowthDuration, &rec.TotalCost, &rec.SoilAnalysis,
		&rec.CreatedAt, &rec.UpdatedAt,
	)

	variety.VarietyName = rec.VarietyName
	rec.SoilData = soil
	rec.VarietyRequirements = variety

	return rec, err
}

func scanRecommendationFertilizers(rows *sql.Rows) ([]domain.RecommendedFertilizer, error) {
	fertilizers := make([]domain.RecommendedFertilizer, 0)

	for rows.Next() {
		var f domain.RecommendedFertilizer
		err := rows.Scan(
			&f.FertilizerName, &f.DosePerHa, &f.TotalDose, &f.Cost,
			&f.NContent, &f.PContent, &f.KContent,
		)
		if err != nil {
			return nil, err
		}
		fertilizers = append(fertilizers, f)
	}

	return fertilizers, rows.Err()
}

func scanRecommendationSchedules(rows *sql.Rows) ([]domain.ApplicationSchedule, error) {
	schedules := make([]domain.ApplicationSchedule, 0)

	for rows.Next() {
		var s domain.ApplicationSchedule
		err := rows.Scan(
			&s.Phase, &s.DaysAfter, &s.NPercent, &s.PPercent, &s.KPercent, &s.Description,
		)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}

	return schedules, rows.Err()
}

// ============ REPOSITORY METHODS ============

// Create - Create recommendation dengan transaction
func (r *MySQLRecommendationRepository) Create(rec domain.Recommendation) functional.Result[domain.Recommendation] {
	return WithTransaction(r.db, func(tx *sql.Tx) (domain.Recommendation, error) {
		// Insert recommendation
		if err := insertRecommendation(tx, rec); err != nil {
			return rec, err
		}

		// Insert fertilizers
		if err := insertRecommendationFertilizers(tx, rec.ID, rec.Fertilizers); err != nil {
			return rec, err
		}

		// Insert schedules
		if err := insertRecommendationSchedules(tx, rec.ID, rec.ApplicationSchedule); err != nil {
			return rec, err
		}

		return rec, nil
	})
}

// insertRecommendation - Pure function untuk insert
func insertRecommendation(tx *sql.Tx, rec domain.Recommendation) error {
	query := buildInsertRecommendationQuery()

	_, err := tx.Exec(
		query,
		rec.ID, rec.UserID, rec.VarietyName, rec.LandArea,
		rec.SoilData.PH, rec.SoilData.Nitrogen, rec.SoilData.Phosphorus, rec.SoilData.Potassium,
		rec.SoilData.COrganik, rec.SoilData.Temperature, rec.SoilData.Humidity,
		rec.VarietyRequirements.NRequirement, rec.VarietyRequirements.PRequirement,
		rec.VarietyRequirements.KRequirement, rec.VarietyRequirements.GrowthDuration,
		rec.TotalCost, rec.SoilAnalysis,
	)

	return err
}

// insertRecommendationFertilizers - Pure function untuk insert fertilizers
func insertRecommendationFertilizers(tx *sql.Tx, recID string, fertilizers []domain.RecommendedFertilizer) error {
	query := buildInsertFertilizerQuery()

	for _, f := range fertilizers {
		_, err := tx.Exec(
			query,
			recID, f.FertilizerName, f.DosePerHa, f.TotalDose,
			f.Cost, f.NContent, f.PContent, f.KContent,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// insertRecommendationSchedules - Pure function untuk insert schedules
func insertRecommendationSchedules(tx *sql.Tx, recID string, schedules []domain.ApplicationSchedule) error {
	query := buildInsertScheduleQuery()

	for _, s := range schedules {
		_, err := tx.Exec(
			query,
			recID, s.Phase, s.DaysAfter, s.NPercent, s.PPercent, s.KPercent, s.Description,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// FindByID - Get recommendation by ID dengan related data
func (r *MySQLRecommendationRepository) FindByID(id string) functional.Result[domain.Recommendation] {
	// Get recommendation
	query := buildSelectRecommendationByIDQuery()
	row := r.db.QueryRow(query, id)

	rec, err := scanRecommendation(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return functional.NewError[domain.Recommendation](NewNotFoundError("recommendation not found"))
		}
		return functional.NewError[domain.Recommendation](err)
	}

	// Get fertilizers
	fertilizers, err := r.getRecommendationFertilizers(id)
	if err != nil {
		return functional.NewError[domain.Recommendation](err)
	}
	rec.Fertilizers = fertilizers

	// Get schedules
	schedules, err := r.getRecommendationSchedules(id)
	if err != nil {
		return functional.NewError[domain.Recommendation](err)
	}
	rec.ApplicationSchedule = schedules

	return functional.NewSuccess(rec)
}

// getRecommendationFertilizers - Helper untuk get fertilizers
func (r *MySQLRecommendationRepository) getRecommendationFertilizers(recID string) ([]domain.RecommendedFertilizer, error) {
	query := buildSelectRecommendationFertilizersQuery()
	rows, err := r.db.Query(query, recID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanRecommendationFertilizers(rows)
}

// getRecommendationSchedules - Helper untuk get schedules
func (r *MySQLRecommendationRepository) getRecommendationSchedules(recID string) ([]domain.ApplicationSchedule, error) {
	query := buildSelectRecommendationSchedulesQuery()
	rows, err := r.db.Query(query, recID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanRecommendationSchedules(rows)
}

// FindByUserID - Get all recommendations by user
func (r *MySQLRecommendationRepository) FindByUserID(userID string) functional.Result[[]domain.Recommendation] {
	query := buildSelectRecommendationsByUserIDQuery()

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return functional.NewError[[]domain.Recommendation](err)
	}
	defer rows.Close()

	recommendations := make([]domain.Recommendation, 0)

	for rows.Next() {
		rec, err := scanRecommendation(rows)
		if err != nil {
			return functional.NewError[[]domain.Recommendation](err)
		}

		// Load related data
		rec.Fertilizers, _ = r.getRecommendationFertilizers(rec.ID)
		rec.ApplicationSchedule, _ = r.getRecommendationSchedules(rec.ID)

		recommendations = append(recommendations, rec)
	}

	return functional.NewSuccess(recommendations)
}

// FindLatestByUser - Get latest N recommendations
func (r *MySQLRecommendationRepository) FindLatestByUser(userID string, limit int) functional.Result[[]domain.Recommendation] {
	query := buildSelectRecommendationsByUserIDQuery() + " LIMIT ?"

	rows, err := r.db.Query(query, userID, limit)
	if err != nil {
		return functional.NewError[[]domain.Recommendation](err)
	}
	defer rows.Close()

	recommendations := make([]domain.Recommendation, 0)

	for rows.Next() {
		rec, err := scanRecommendation(rows)
		if err != nil {
			return functional.NewError[[]domain.Recommendation](err)
		}

		// Load related data
		rec.Fertilizers, _ = r.getRecommendationFertilizers(rec.ID)
		rec.ApplicationSchedule, _ = r.getRecommendationSchedules(rec.ID)

		recommendations = append(recommendations, rec)
	}

	return functional.NewSuccess(recommendations)
}

// Delete - Delete recommendation (cascade delete via foreign key)
func (r *MySQLRecommendationRepository) Delete(id string) functional.Result[bool] {
	result, err := r.db.Exec("DELETE FROM recommendations WHERE id = ?", id)
	if err != nil {
		return functional.NewError[bool](err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return functional.NewError[bool](err)
	}

	if affected == 0 {
		return functional.NewError[bool](NewNotFoundError("recommendation not found"))
	}

	return functional.NewSuccess(true)
}