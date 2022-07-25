package recipes

import (
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/utils"
	"gorm.io/gorm"
)

type Recipe struct {
	ID          uuid.UUID                `gorm:"primaryKey"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt           `gorm:"index"`
	Name        string
	Description *string
	Ingredients []ingredients.Ingredient `gorm:"many2many:recipe_ingredients;"`
	// todo replace by user
	CreatedBy uuid.UUID
}

func (self *Recipe) IsGlutenFree() bool {
    ingredient := utils.First(self.Ingredients, func (ingredient ingredients.Ingredient) bool {
        return !ingredient.IsGlutenFree
    })
	
    return ingredient == nil
}
