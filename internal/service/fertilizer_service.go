package service

import (
	"errors"
	"fertirice/internal/domain"
	"fertirice/internal/functional"
	"math"
	"time"
)


func CalculateNitrogenDose(soilN, targetN, landArea float64) float64 {
	return calculateDose(soilN, targetN, landArea, 0.46) 
}

func CalculatePhosphorusDose(soilP, targetP, landArea float64) float64 {
	return calculateDose(soilP, targetP, landArea, 0.36) * 2.29
}

func CalculatePotassiumDose(soilK, targetK, landArea float64) float64 {
	return calculateDose(soilK, targetK, landArea, 0.60) * 1.2
}

func calculateDose(soilContent, targetContent, landArea, fertilizerContent float64) float64 {
	deficit := math.Max(0, targetContent-soilContent)
	return (deficit * landArea) / fertilizerContent
}

func FilterByDose(fertilizers []domain.FertilizerDose, minDose float64) []domain.FertilizerDose {
	result := make([]domain.FertilizerDose, 0)
	for _, f := range fertilizers {
		if f.DosePerHa >= minDose {
			result = append(result, f)
		}
	}
	return result
}

func SumDosesRecursive(fertilizers []domain.FertilizerDose) float64 {
	if len(fertilizers) == 0 {
		return 0
	}
	return fertilizers[0].TotalDose + SumDosesRecursive(fertilizers[1:])
}

func CreateDoseCalculator(landArea float64) func(float64, float64, float64) float64 {
	return func(soilContent, targetContent, fertilizerContent float64) float64 {
		return calculateDose(soilContent, targetContent, landArea, fertilizerContent)
	}
}

func UpdateRecommendation(rec domain.Recommendation, newCost float64) domain.Recommendation {
	rec.TotalCost = newCost
	rec.UpdatedAt = time.Now()
	return rec
}

func ReduceTotalCost(fertilizers []domain.FertilizerDose) float64 {
	return reduce(fertilizers, 0.0, func(acc float64, f domain.FertilizerDose) float64 {
		return acc + f.Cost
	})
}

func reduce[T any, R any](slice []T, initial R, fn func(R, T) R) R {
	result := initial
	for _, item := range slice {
		result = fn(result, item)
	}
	return result
}

func MapToDoses(nDose, pDose, kDose, landArea float64) []domain.FertilizerDose {
	return []domain.FertilizerDose{
		{
			FertilizerName: "Urea",
			DosePerHa:      nDose / landArea,
			TotalDose:      nDose,
			Cost:           nDose * 2500,
			NContent:       46.0,
			PContent:       0,
			KContent:       0,
		},
		{
			FertilizerName: "SP-36",
			DosePerHa:      pDose / landArea,
			TotalDose:      pDose,
			Cost:           pDose * 3200,
			NContent:       0,
			PContent:       36.0,
			KContent:       0,
		},
		{
			FertilizerName: "KCl",
			DosePerHa:      kDose / landArea,
			TotalDose:      kDose,
			Cost:           kDose * 4500,
			NContent:       0,
			PContent:       0,
			KContent:       60.0,
		},
	}
}


func ConvertToRecommendedFertilizers(
	doses []domain.FertilizerDose,
) []domain.RecommendedFertilizer {

	result := make([]domain.RecommendedFertilizer, len(doses))

	for i, dose := range doses {
		result[i] = domain.RecommendedFertilizer(dose)
	}

	return result
}


func MapToRecommendedFertilizers(
	doses []domain.FertilizerDose,
) []domain.RecommendedFertilizer {

	return mapSlice(doses, func(dose domain.FertilizerDose) domain.RecommendedFertilizer {
		return domain.RecommendedFertilizer(dose)
	})
}


func mapSlice[T any, R any](slice []T, fn func(T) R) []R {
	result := make([]R, len(slice))
	for i, item := range slice {
		result[i] = fn(item)
	}
	return result
}


func CalculateAllDosesConcurrent(soil domain.SoilData, variety domain.VarietyRequirements, landArea float64) (float64, float64, float64) {
	type doseResult struct {
		nutrient string
		dose     float64
	}

	ch := make(chan doseResult, 3)

	go func() {
		dose := CalculateNitrogenDose(soil.Nitrogen, variety.NRequirement, landArea)
		ch <- doseResult{"N", dose}
	}()

	go func() {
		dose := CalculatePhosphorusDose(soil.Phosphorus, variety.PRequirement, landArea)
		ch <- doseResult{"P", dose}
	}()

	go func() {
		dose := CalculatePotassiumDose(soil.Potassium, variety.KRequirement, landArea)
		ch <- doseResult{"K", dose}
	}()

	results := make(map[string]float64)
	for i := 0; i < 3; i++ {
		result := <-ch
		results[result.nutrient] = result.dose
	}

	return results["N"], results["P"], results["K"]
}

// func GenerateRecommendation(req domain.RecommendationRequest, userID string) domain.Result[domain.Recommendation] {
// 	if err := validateRequest(req); err != nil {
// 		return domain.NewError[domain.Recommendation](err)
// 	}

// 	variety, err := GetRiceVariety(req.VarietyName)
// 	if err != nil {
// 		return domain.NewError[domain.Recommendation](err)
// 	}

// 	nDose, pDose, kDose := CalculateAllDosesConcurrent(req.SoilData, variety, req.LandArea)
	
// 	fertilizerDoses := MapToDoses(nDose, pDose, kDose, req.LandArea)
	
// 	recommendedFertilizers := ConvertToRecommendedFertilizers(fertilizerDoses)
	
// 	totalCost := ReduceTotalCost(fertilizerDoses)
	
// 	schedule := GenerateApplicationSchedule(variety.GrowthDuration)
// 	soilAnalysis := AnalyzeSoilCondition(req.SoilData)

// 	recommendation := domain.Recommendation{
// 		ID:                  generateID(),
// 		UserID:              userID,
// 		VarietyName:         req.VarietyName,
// 		SoilData:            req.SoilData,
// 		VarietyRequirements: variety,
// 		LandArea:            req.LandArea,
// 		Fertilizers:         recommendedFertilizers, 
// 		ApplicationSchedule: schedule,
// 		TotalCost:           totalCost,
// 		SoilAnalysis:        soilAnalysis,
// 		CreatedAt:           time.Now(),
// 		UpdatedAt:           time.Now(),
// 	}

// 	return domain.NewSuccess(recommendation)
// }

func GenerateRecommendation(
	req domain.RecommendationRequest,
	userID string,
) functional.Result[domain.Recommendation] {

	if err := validateRequest(req); err != nil {
		return functional.NewError[domain.Recommendation](err)
	}

	variety, err := GetRiceVariety(req.VarietyName)
	if err != nil {
		return functional.NewError[domain.Recommendation](err)
	}

	nDose, pDose, kDose := CalculateAllDosesConcurrent(
		req.SoilData,
		variety,
		req.LandArea,
	)

	fertilizerDoses := MapToDoses(nDose, pDose, kDose, req.LandArea)
	recommendedFertilizers := ConvertToRecommendedFertilizers(fertilizerDoses)
	totalCost := ReduceTotalCost(fertilizerDoses)

	schedule := GenerateApplicationSchedule(variety.GrowthDuration)
	soilAnalysis := AnalyzeSoilCondition(req.SoilData)

	recommendation := domain.Recommendation{
		ID:                  generateID(),
		UserID:              userID,
		VarietyName:         req.VarietyName,
		SoilData:            req.SoilData,
		VarietyRequirements: variety,
		LandArea:            req.LandArea,
		Fertilizers:         recommendedFertilizers,
		ApplicationSchedule: schedule,
		TotalCost:           totalCost,
		SoilAnalysis:        soilAnalysis,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	return functional.NewSuccess(recommendation)
}



func validateRequest(req domain.RecommendationRequest) error {
	if req.LandArea <= 0 {
		return errors.New("land area must be greater than 0")
	}
	if req.VarietyName == "" {
		return errors.New("variety name is required")
	}
	return nil
}

func GetRiceVariety(name string) (domain.VarietyRequirements, error) {
	varieties := map[string]domain.VarietyRequirements{
		"IR64": {
			VarietyName:    "IR64",
			NRequirement:   120,
			PRequirement:   40,
			KRequirement:   60,
			GrowthDuration: 120,
		},
		"Ciherang": {
			VarietyName:    "Ciherang",
			NRequirement:   130,
			PRequirement:   45,
			KRequirement:   65,
			GrowthDuration: 125,
		},
		"Inpari": {
			VarietyName:    "Inpari",
			NRequirement:   140,
			PRequirement:   50,
			KRequirement:   70,
			GrowthDuration: 115,
		},
	}

	if variety, ok := varieties[name]; ok {
		return variety, nil
	}
	return domain.VarietyRequirements{}, errors.New("variety not found")
}

func generateID() string {
	return "REC-" + time.Now().Format("20060102150405")
}

func GenerateApplicationSchedule(growthDuration int) []domain.ApplicationSchedule {
	return []domain.ApplicationSchedule{
		{
			Phase:       "Vegetatif Awal",
			DaysAfter:   7,
			NPercent:    0.40,
			PPercent:    1.0,
			KPercent:    0.50,
			Description: "Pemberian awal untuk pertumbuhan daun dan akar",
		},
		{
			Phase:       "Vegetatif Akhir",
			DaysAfter:   30,
			NPercent:    0.30,
			PPercent:    0,
			KPercent:    0.30,
			Description: "Mendukung pembentukan anakan",
		},
		{
			Phase:       "Generatif",
			DaysAfter:   60,
			NPercent:    0.30,
			PPercent:    0,
			KPercent:    0.20,
			Description: "Pembungaan dan pengisian bulir",
		},
	}
}

func AnalyzeSoilCondition(soil domain.SoilData) string {
	pHStatus := analyzePH(soil.PH)
	nStatus := analyzeNutrient(soil.Nitrogen, 0.20, 0.50)
	pStatus := analyzeNutrient(soil.Phosphorus, 10, 25)
	kStatus := analyzeNutrient(soil.Potassium, 0.3, 0.6)

	return "pH: " + pHStatus + ", N: " + nStatus + ", P: " + pStatus + ", K: " + kStatus
}

func analyzePH(pH float64) string {
	if pH < 6.0 {
		return "Asam"
	} else if pH <= 7.0 {
		return "Netral"
	}
	return "Basa"
}

func analyzeNutrient(value, lowThreshold, highThreshold float64) string {
	if value < lowThreshold {
		return "Rendah"
	} else if value <= highThreshold {
		return "Sedang"
	}
	return "Tinggi"
}