package ingredients

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/constants"
	"gitlab.com/alegent/welsh-academy/middlewares"
	"gitlab.com/alegent/welsh-academy/mistake"
	"gitlab.com/alegent/welsh-academy/users"
	"gitlab.com/alegent/welsh-academy/utils"
	"gorm.io/gorm"
	"net/http"
	"time"
)

func GetIngredients(ctx *gin.Context) {
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)
	page := utils.ContextGet[middlewares.Page](ctx, constants.CtxPageBind)

	var ingredients []Ingredient
	query := db.Limit(page.Length)
	query = query.Offset(page.Offset)
	query = query.Order("created_at asc")
	query = query.Where("name like ?", fmt.Sprintf("%%%s%%", ctx.Query("s")))

	if err := query.Find(&ingredients).Error; err != nil {
		utils.ContextAbortWithError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, utils.Map(ingredients, IngredientResponseFromIngredient))
}

func GetIngredient(ctx *gin.Context) {
	ingredient := utils.ContextGet[Ingredient](ctx, constants.CtxUriBind)
	ctx.JSON(http.StatusOK, IngredientResponseFromIngredient(ingredient))
}

func NewIngredient(ctx *gin.Context) {
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)
	user := utils.ContextGet[users.User](ctx, constants.CtxUser)
	request := utils.ContextGet[NewIngredientRequest](ctx, constants.CtxRequestBind)

	if request.Name == "" {
		utils.ContextAbortWithMistake(ctx, http.StatusBadRequest, mistake.MistakeDetail{
			Error:       "INVALID_NAME",
			Description: "'name' cannot be empty or invalid",
			Field: func() *string {
				field := "name"
				return &field
			}(),
		})

		return
	}

	if request.IsGlutenFree == nil {
		glutenFree := false
		request.IsGlutenFree = &glutenFree
	}

	ingredient := Ingredient{
		ID:           uuid.NewString(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		DeletedAt:    gorm.DeletedAt{},
		Name:         request.Name,
		IsGlutenFree: *request.IsGlutenFree,
		CreatedBy:    user.ID,
	}

	if err := db.Create(&ingredient).Error; err != nil {
		utils.ContextAbortWithError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, IngredientResponseFromIngredient(&ingredient))
}

func DeleteIngredient(ctx *gin.Context) {
	db := *utils.ContextGet[*gorm.DB](ctx, constants.CtxDb)
	ingredient := utils.ContextGet[Ingredient](ctx, constants.CtxUriBind)

	if err := db.Delete(&ingredient).Error; err != nil {
		utils.ContextAbortWithError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}
