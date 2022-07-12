package recipes

import (
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/ingredients"
)

type RecipeResponse struct {
	ID          uuid.UUID                        `json:"id"`
	CreatedAt   time.Time                        `json:"created_at"`
	UpdatedAt   time.Time                        `json:"updated_at"`
	Name        string                           `json:"name"`
	Description *string                          `json:"description"`
	Ingredients []ingredients.IngredientResponse `json:"ingredients"`
	CreatedBy   uuid.UUID                        `json:"created_by"`
}
