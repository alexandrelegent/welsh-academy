package recipes

import "github.com/google/uuid"

type NewRecipeRequest struct {
	Name        string      `json:"name"`
	Description *string     `json:"description"`
	Ingredients []uuid.UUID `json:"ingredients"`
}

type UpdateRecipeRequest struct {
	Description *string     `json:"description"`
	Ingredients []uuid.UUID `json:"ingredients"`
}
