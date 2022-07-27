package ingredients

import (
	"time"
)

type IngredientResponse struct {
	ID           string    `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Name         string    `json:"name"`
	IsGlutenFree bool      `json:"is_gluten_free"`
	CreatedBy    string    `json:"created_by"`
}

func IngredientResponseFromIngredient(ingredient *Ingredient) IngredientResponse {
	return IngredientResponse{
		ID:           ingredient.ID,
		CreatedAt:    ingredient.CreatedAt,
		UpdatedAt:    ingredient.UpdatedAt,
		Name:         ingredient.Name,
		IsGlutenFree: ingredient.IsGlutenFree,
		CreatedBy:    ingredient.CreatedBy,
	}
}
