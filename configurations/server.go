package configurations

import (
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/middlewares"
	"gitlab.com/alegent/welsh-academy/recipes"
	"net/http"

	"github.com/gin-gonic/gin"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/gorm"
)

// WelshServer
// Function to return an already configured server (e.g.: routes are defined)
// It seems that group could be used more, however it really makes the code harder to read.
// I preferred redundancy to keep it clean and configurable on an endpoint basis.
func WelshServer(db *gorm.DB) *gin.Engine {
	server := gin.Default()

	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "UP"})
	})

	group := server.Group("", func(ctx *gin.Context) {
		ctx.Set(constants.CtxDb, db)
	})

	{
		group.POST(
			"/users",
			middlewares.Authentication(db),
			middlewares.Role(false, users.Admin),
			middlewares.RequestBind[users.NewUserRequest],
			users.NewUser,
		)

		group.GET(
			"/users/:id",
			middlewares.Authentication(db),
			middlewares.UriBind[users.User],
			middlewares.Role(true, users.Admin),
			users.GetUser,
		)

		group.PUT(
			"/users/:id",
			middlewares.Authentication(db),
			middlewares.UriBind[users.User],
			middlewares.Role(true, users.Admin),
			middlewares.RequestBind[users.UpdateUserRequest],
			users.UpdateUser,
		)

		group.DELETE(
			"/users/:id",
			middlewares.Authentication(db),
			middlewares.UriBind[users.User],
			middlewares.Role(true, users.Admin),
			users.DeleteUser,
		)
	}

	{
		group.GET(
			"/ingredients",
			middlewares.PageBind,
			ingredients.GetIngredients,
		)

		group.GET(
			"/ingredients/:id",
			middlewares.UriBind[ingredients.Ingredient],
			ingredients.GetIngredient,
		)

		group.POST(
			"/ingredients",
			middlewares.Authentication(db),
			middlewares.Role(false, users.CheddarLover, users.Admin),
			middlewares.RequestBind[ingredients.NewIngredientRequest],
			ingredients.NewIngredient,
		)

		group.DELETE(
			"/ingredients/:id",
			middlewares.Authentication(db),
			middlewares.Role(false, users.CheddarLover, users.Admin),
			middlewares.UriBind[ingredients.Ingredient],
			ingredients.DeleteIngredient,
		)
	}

	{
		group.GET(
			"/recipes",
			middlewares.PageBind,
			recipes.GetRecipes,
		)

		group.GET(
			"/recipes/:id",
			middlewares.UriBind[recipes.Recipe],
			recipes.GetRecipe,
		)

		group.POST(
			"/recipes",
			middlewares.Authentication(db),
			middlewares.Role(false, users.CheddarLover, users.Admin),
			middlewares.RequestBind[recipes.NewRecipeRequest],
			recipes.NewRecipe,
		)

		group.PUT(
			"/recipes/:id",
			middlewares.Authentication(db),
			middlewares.Role(false, users.CheddarLover, users.Admin),
			middlewares.UriBind[recipes.Recipe],
			middlewares.RequestBind[recipes.NewRecipeRequest],
			recipes.UpdateRecipe,
		)
		group.DELETE(
			"/recipes/:id/",
			middlewares.Authentication(db),
			middlewares.Role(false, users.CheddarLover, users.Admin),
			middlewares.UriBind[recipes.Recipe],
			recipes.DeleteRecipe,
		)

		group.PUT(
			"/recipes/:id/star",
			middlewares.Authentication(db),
			middlewares.UriBind[recipes.Recipe],
			recipes.StarRecipe,
		)
		group.DELETE(
			"/recipes/:id/star",
			middlewares.Authentication(db),
			middlewares.UriBind[recipes.Recipe],
			recipes.UnstarRecipe,
		)
	}

	return server
}
