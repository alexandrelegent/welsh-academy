package recipes

import (
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gorm.io/gorm"
)

type Recipe struct {
	ID          uuid.UUID `gorm:"primaryKey"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	Name        string
	Description *string
	Ingredients []ingredients.Ingredient `gorm:"many2many:recipe_ingredients;"`
	CreatedBy   uuid.UUID
}

// IsGlutenFree method    
func (self *Recipe) IsGlutenFree() bool {
	for _, ingredient := range self.Ingredients {
		if !ingredient.IsGlutenFree {
			return false
		}
	}

	return true
}
