package service

import (
	"fertirice/internal/domain"
	"fertirice/internal/functional"
	"fertirice/internal/repository"
)

type RecommendationService struct {
	repo repository.RecommendationRepository
}

func NewRecommendationService(repo repository.RecommendationRepository) *RecommendationService {
	return &RecommendationService{repo: repo}
}

// CreateRecommendation - Generate DAN SIMPAN rekomendasi
func (s *RecommendationService) CreateRecommendation(req domain.RecommendationRequest, userID string) functional.Result[domain.Recommendation] {
	// Generate recommendation menggunakan existing logic
	recResult := GenerateRecommendation(req, userID)
	
	if recResult.IsError() {
		return recResult
	}
	
	recommendation := recResult.Value
	
	// 🔥 SIMPAN KE DATABASE - INI YANG HILANG!
	saveResult := s.repo.Create(recommendation)
	
	if saveResult.IsError() {
		return functional.NewError[domain.Recommendation](saveResult.Error)
	}
	
	return functional.NewSuccess(recommendation)
}

// GetRecommendation - Get by ID
func (s *RecommendationService) GetRecommendation(id string) functional.Result[domain.Recommendation] {
	return s.repo.FindByID(id)
}

// GetUserHistory - Get all recommendations by user
func (s *RecommendationService) GetUserHistory(userID string) functional.Result[[]domain.Recommendation] {
	return s.repo.FindByUserID(userID)
}

// GetLatestRecommendations - Get latest N recommendations
func (s *RecommendationService) GetLatestRecommendations(userID string, limit int) functional.Result[[]domain.Recommendation] {
	return s.repo.FindLatestByUser(userID, limit)
}

// DeleteRecommendation - Delete recommendation
func (s *RecommendationService) DeleteRecommendation(id string) functional.Result[bool] {
	return s.repo.Delete(id)
}