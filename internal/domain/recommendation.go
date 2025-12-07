package domain

import "time"

type Recommendation struct {
	ID                  string                 `json:"id"`
	UserID              string                 `json:"user_id"`
	VarietyName         string                 `json:"variety_name"`
	LandArea            float64                `json:"land_area"` 
	SoilData            SoilData               `json:"soil_data"`
	VarietyRequirements VarietyRequirements    `json:"variety_requirements"`
	Fertilizers         []RecommendedFertilizer `json:"fertilizers"`
	ApplicationSchedule []ApplicationSchedule   `json:"application_schedule"`
	TotalCost           float64                `json:"total_cost"`
	SoilAnalysis        string                 `json:"soil_analysis"`
	CreatedAt           time.Time              `json:"created_at"`
	UpdatedAt           time.Time              `json:"updated_at"`
}

// SoilData - Data analisis tanah
type SoilData struct {
	PH          float64 `json:"ph"`
	Nitrogen    float64 `json:"nitrogen"`     // % N
	Phosphorus  float64 `json:"phosphorus"`   // ppm P
	Potassium   float64 `json:"potassium"`    // me/100g K
	COrganik    float64 `json:"c_organik"`    // % C-Organik
	Temperature float64 `json:"temperature"`  // °C
	Humidity    float64 `json:"humidity"`     // %
}

// VarietyRequirements - Kebutuhan varietas padi
type VarietyRequirements struct {
	VarietyName    string  `json:"variety_name"`
	NRequirement   float64 `json:"n_requirement"`    // kg/ha
	PRequirement   float64 `json:"p_requirement"`    // kg/ha
	KRequirement   float64 `json:"k_requirement"`    // kg/ha
	GrowthDuration int     `json:"growth_duration"`  // days
}

// RecommendedFertilizer - Pupuk yang direkomendasikan
type RecommendedFertilizer struct {
	FertilizerName string  `json:"fertilizer_name"`
	DosePerHa      float64 `json:"dose_per_ha"`  // kg/ha
	TotalDose      float64 `json:"total_dose"`   // kg
	Cost           float64 `json:"cost"`         // IDR
	NContent       float64 `json:"n_content"`    // %
	PContent       float64 `json:"p_content"`    // %
	KContent       float64 `json:"k_content"`    // %
}

// ApplicationSchedule - Jadwal aplikasi pemupukan
type ApplicationSchedule struct {
	Phase       string  `json:"phase"`
	DaysAfter   int     `json:"days_after"`
	NPercent    float64 `json:"n_percent"`
	PPercent    float64 `json:"p_percent"`
	KPercent    float64 `json:"k_percent"`
	Description string  `json:"description"`
}

// FertilizerDose - Dosis pupuk untuk service layer
type FertilizerDose struct {
	FertilizerName string  `json:"fertilizer_name"`
	DosePerHa      float64 `json:"dose_per_ha"`  // kg/ha
	TotalDose      float64 `json:"total_dose"`   // kg
	Cost           float64 `json:"cost"`         // IDR
	NContent       float64 `json:"n_content"`    // %
	PContent       float64 `json:"p_content"`    // %
	KContent       float64 `json:"k_content"`    // %
}

// RecommendationRequest - Input request untuk create recommendation
type RecommendationRequest struct {
	SoilData    SoilData `json:"soil_data" binding:"required"`
	VarietyName string   `json:"variety_name" binding:"required"`
	LandArea    float64  `json:"land_area" binding:"required,gt=0"`
}