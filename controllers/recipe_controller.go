package controllers

import (
	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/models"
	"gitlab.com/alegent/welsh-academy/utils"
	"gitlab.com/alegent/welsh-academy/views"
)

func GetRecipes(ctx *gin.Context)   {}
func GetRecipe(ctx *gin.Context)    {}
func NewRecipe(ctx *gin.Context)    {}
func UpdateRecipe(ctx *gin.Context) {}
func DeleteRecipe(ctx *gin.Context) {}
func StarRecipe(ctx *gin.Context)   {}
func UnstarRecipe(ctx *gin.Context) {}

func RecipeIntoResponse(recipe *models.Recipe) views.RecipeResponse {
	return views.RecipeResponse{
		ID:          recipe.ID,
		CreatedAt:   recipe.CreatedAt,
		UpdatedAt:   recipe.UpdatedAt,
		Name:        recipe.Name,
		Description: recipe.Description,
		Ingredients: utils.Map(recipe.Ingredients, IngredientIntoResponse),
		CreatedBy:   recipe.CreatedBy,
	}
}
