package service_test

import (
	"testing"

	"fertirice/internal/domain"
	"fertirice/internal/service"
)

func TestCalculateNitrogenDose(t *testing.T) {
	tests := []struct {
		name     string
		soilN    float64
		targetN  float64
		landArea float64
		expected float64
	}{
		{
			name:     "Normal calculation",
			soilN:    0.15,
			targetN:  120,
			landArea: 1.5,
			expected: 391.30,
		},
		{
			name:     "Zero deficit",
			soilN:    120,
			targetN:  120,
			landArea: 1.5,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := service.CalculateNitrogenDose(tt.soilN, tt.targetN, tt.landArea)

			if diff := result - tt.expected; diff > 1.0 || diff < -1.0 {
				t.Errorf("Expected ~%.2f, got %.2f", tt.expected, result)
			}
		})
	}
}

func TestReduceTotalCost(t *testing.T) {
	fertilizers := []domain.FertilizerDose{
		{Cost: 100000},
		{Cost: 200000},
		{Cost: 150000},
	}

	expected := 450000.0
	result := service.ReduceTotalCost(fertilizers)

	if result != expected {
		t.Errorf("Expected %.2f, got %.2f", expected, result)
	}
}

func TestFilterByDose(t *testing.T) {
	fertilizers := []domain.FertilizerDose{
		{DosePerHa: 100},
		{DosePerHa: 50},
		{DosePerHa: 200},
		{DosePerHa: 30},
	}

	filtered := service.FilterByDose(fertilizers, 60)

	if len(filtered) != 2 {
		t.Errorf("Expected 2 fertilizers, got %d", len(filtered))
	}
}

func TestSumDosesRecursive(t *testing.T) {
	fertilizers := []domain.FertilizerDose{
		{TotalDose: 100},
		{TotalDose: 200},
		{TotalDose: 150},
	}

	expected := 450.0
	result := service.SumDosesRecursive(fertilizers)

	if result != expected {
		t.Errorf("Expected %.2f, got %.2f", expected, result)
	}
}

func TestGenerateRecommendation(t *testing.T) {
	req := domain.RecommendationRequest{
		SoilData: domain.SoilData{
			PH:         6.5,
			Nitrogen:   0.15,
			Phosphorus: 12,
			Potassium:  0.35,
		},
		VarietyName: "IR64",
		LandArea:    1.5,
	}

	result := service.GenerateRecommendation(req, "test-user")

	if !result.IsSuccess() {
		t.Errorf("Expected success, got error: %v", result.Error)
	}

	rec := result.Value

	if rec.ID == "" {
		t.Error("Recommendation ID should not be empty")
	}

	if len(rec.Fertilizers) != 3 {
		t.Errorf("Expected 3 fertilizers, got %d", len(rec.Fertilizers))
	}

	if rec.TotalCost <= 0 {
		t.Error("Total cost should be positive")
	}
}