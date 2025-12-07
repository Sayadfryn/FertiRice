package handler

import (
	"encoding/json"
	"net/http"

	"fertirice/internal/domain"
	"fertirice/internal/middleware"
	"fertirice/internal/service"
	"fertirice/pkg/response"
	"fertirice/pkg/router"
)


func decodeRecommendationRequest(r *http.Request) (domain.RecommendationRequest, error) {
	var req domain.RecommendationRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	return req, err
}

func decodeSoilData(r *http.Request) (domain.SoilData, error) {
	var soil domain.SoilData
	err := json.NewDecoder(r.Body).Decode(&soil)
	return soil, err
}


func CreateRecommendation(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRecommendationRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	userID := middleware.GetUserID(r)

	result := service.GenerateRecommendation(req, userID)

	if !result.IsSuccess() {
		response.Error(w, http.StatusBadRequest, result.Error.Error())
		return
	}

	response.Created(w, result.Value, "Rekomendasi pemupukan berhasil dibuat")
}

func GetRecommendation(w http.ResponseWriter, r *http.Request) {
	id := router.Param(r, "id")

	mockRec := createMockRecommendation(id)

	response.Success(w, mockRec, "Data rekomendasi ditemukan")
}

func GetRecommendationHistory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	history := createMockHistory(userID)

	response.Success(w, history, "Riwayat rekomendasi berhasil diambil")
}

func AnalyzeSoil(w http.ResponseWriter, r *http.Request) {
	soilData, err := decodeSoilData(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid soil data: "+err.Error())
		return
	}

	analysis := service.AnalyzeSoilCondition(soilData)

	recommendations := generateSoilRecommendations(soilData)

	result := createAnalysisResult(soilData, analysis, recommendations)

	response.Success(w, result, "Analisis tanah berhasil")
}

func EstimateCost(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRecommendationRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request: "+err.Error())
		return
	}

	variety, err := service.GetRiceVariety(req.VarietyName)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	nDose, pDose, kDose := service.CalculateAllDosesConcurrent(
		req.SoilData, variety, req.LandArea,
	)

	fertilizers := service.MapToDoses(nDose, pDose, kDose, req.LandArea)

	totalCost := service.ReduceTotalCost(fertilizers)

	result := createCostEstimationResult(req.LandArea, fertilizers, totalCost)

	response.Success(w, result, "Estimasi biaya berhasil dihitung")
}


func createAnalysisResult(soil domain.SoilData, analysis string, recommendations []string) map[string]interface{} {
	return map[string]interface{}{
		"soil_data":       soil,
		"analysis":        analysis,
		"recommendations": recommendations,
	}
}

func createCostEstimationResult(landArea float64, fertilizers []domain.FertilizerDose, totalCost float64) map[string]interface{} {
	return map[string]interface{}{
		"land_area":   landArea,
		"fertilizers": fertilizers,
		"total_cost":  totalCost,
		"cost_per_ha": calculateCostPerHa(totalCost, landArea),
	}
}

func calculateCostPerHa(totalCost, landArea float64) float64 {
	if landArea == 0 {
		return 0
	}
	return totalCost / landArea
}


func createMockRecommendation(id string) domain.Recommendation {
	return domain.Recommendation{
		ID:     id,
		UserID: "user-123",
		SoilData: domain.SoilData{
			Nitrogen:   0.15,
			Phosphorus: 12,
			Potassium:  0.35,
			PH:         6.5,
		},
		LandArea:  1.5,
		TotalCost: 1250000,
	}
}

func createMockHistory(userID string) []domain.Recommendation {
	return []domain.Recommendation{
		createMockRecommendation("REC-001"),
		createMockRecommendation("REC-002"),
	}
}


func generateSoilRecommendations(soil domain.SoilData) []string {
	recommendations := make([]string, 0)

	addIfLow := func(value, threshold float64, msg string) {
		if value < threshold {
			recommendations = append(recommendations, msg)
		}
	}

	addIfLow(soil.PH, 6.0, "pH tanah rendah, pertimbangkan pemberian kapur")
	addIfLow(soil.Nitrogen, 0.20, "Kadar nitrogen rendah, tingkatkan dosis Urea")
	addIfLow(soil.Phosphorus, 10, "Kadar fosfor rendah, tambahkan pupuk SP-36")
	addIfLow(soil.Potassium, 0.30, "Kadar kalium rendah, gunakan pupuk KCl")

	return recommendations
}