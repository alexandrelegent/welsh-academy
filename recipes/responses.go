package recipes

import (
	"gitlab.com/alegent/welsh-academy/utils"
	"time"

	"gitlab.com/alegent/welsh-academy/ingredients"
)

type RecipeResponse struct {
	ID          string                           `json:"id"`
	CreatedAt   time.Time                        `json:"created_at"`
	UpdatedAt   time.Time                        `json:"updated_at"`
	Name        string                           `json:"name"`
	Description *string                          `json:"description"`
	Ingredients []ingredients.IngredientResponse `json:"ingredients"`
	CreatedBy   string                           `json:"created_by"`
}

func RecipeResponseFromRecipe(recipe *Recipe) RecipeResponse {
	return RecipeResponse{
		ID:          recipe.ID,
		CreatedAt:   recipe.CreatedAt,
		UpdatedAt:   recipe.UpdatedAt,
		Name:        recipe.Name,
		Description: recipe.Description,
		Ingredients: utils.Map(recipe.Ingredients, ingredients.IngredientResponseFromIngredient),
		CreatedBy:   recipe.CreatedBy,
	}
}
