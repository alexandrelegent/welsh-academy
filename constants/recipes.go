package constants

import (
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/recipes"
	"gorm.io/gorm"
)

var CheeseBurgerRecipies = recipes.Recipe{
	ID:        uuid.NewString(),
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
	DeletedAt: gorm.DeletedAt{},
	Name:      "Cheese Burger",
	Description: func() *string {
		description := "A burger with cheese"
		return &description
	}(),
	Ingredients: []ingredients.Ingredient{
		CheddarIngredient, BreadBunIngredient,
	},
	CreatedBy: CheddarLoverUser.ID,
}
