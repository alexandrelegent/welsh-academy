package constants

import (
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gorm.io/gorm"
)

var CheddarIngredient = ingredients.Ingredient{
	ID:           uuid.NewString(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Cheddar",
	IsGlutenFree: true,
	CreatedBy:    CheddarLoverUser.ID,
}

var BreadBunIngredient = ingredients.Ingredient{
	ID:           uuid.NewString(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Bread Bun",
	IsGlutenFree: false,
	CreatedBy:    CheddarLoverUser.ID,
}

var SteakIngredient = ingredients.Ingredient{
	ID:           uuid.NewString(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Steak",
	IsGlutenFree: true,
	CreatedBy:    CheddarLoverUser.ID,
}

var FriesIngredient = ingredients.Ingredient{
	ID:           uuid.NewString(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Fries",
	IsGlutenFree: false,
	CreatedBy:    CheddarLoverUser.ID,
}
