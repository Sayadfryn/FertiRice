package domain

import "time"

type Fertilizer struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	NContent    float64   `json:"n_content"` 
	PContent    float64   `json:"p_content"`   
	KContent    float64   `json:"k_content"`    
	PricePerKg  float64   `json:"price_per_kg"` 
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

const (
	TypeNitrogen   = "Nitrogen"
	TypePhosphorus = "Phosphorus"
	TypePotassium  = "Potassium"
	TypeNPK        = "NPK"
)

func CreateFertilizer(id, name, fertType string, nContent, pContent, kContent, pricePerKg float64, description string) Fertilizer {
	return Fertilizer{
		ID:          id,
		Name:        name,
		Type:        fertType,
		NContent:    nContent,
		PContent:    pContent,
		KContent:    kContent,
		PricePerKg:  pricePerKg,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}

func (f Fertilizer) CalculateCost(dose float64) float64 {
	return dose * f.PricePerKg
}

func (f Fertilizer) IsNitrogen() bool {
	return f.Type == TypeNitrogen
}

func (f Fertilizer) IsPhosphorus() bool {
	return f.Type == TypePhosphorus
}

func (f Fertilizer) IsPotassium() bool {
	return f.Type == TypePotassium
}