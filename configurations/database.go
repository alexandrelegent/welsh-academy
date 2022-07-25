package configurations

import (
	"log"
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/recipes"
	"gitlab.com/alegent/welsh-academy/users"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
    Password = "password"
	HashPassword = "f1d0ab3e5d677dbf3839e506c95e9a35c657e99ae500a739475e6fbc4d3367fe3864966b040089059876befe188394343a60ef8bf807470cdfa5089a86f758ac"
)

// Following are some constant to be use during tests,
// just to have some data to work for this preview.

var AdminUser = users.User{
	ID:        uuid.New(),
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
	DeletedAt: gorm.DeletedAt{},
	Username:  "admin",
	Password:  HashPassword,
	Role:      users.Admin,
}

var CheddarLoverUser = users.User{
	ID:        uuid.New(),
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
	DeletedAt: gorm.DeletedAt{},
	Username:  "cheddar_lover",
	Password:  HashPassword,
	Role:      users.Basic,
}

var BasicUser = users.User{
	ID:        uuid.New(),
	CreatedAt: time.Now(),
	UpdatedAt: time.Now(),
	DeletedAt: gorm.DeletedAt{},
	Username:  "basic",
	Password:  HashPassword,
	Role:      users.Basic,
}

var CheddarIngredient = ingredients.Ingredient{
	ID:           uuid.New(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Cheddar",
	IsGlutenFree: true,
	CreatedBy:    CheddarLoverUser.ID,
}

var BreadBunIngredient = ingredients.Ingredient{
	ID:           uuid.New(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Bread Bun",
	IsGlutenFree: false,
	CreatedBy:    CheddarLoverUser.ID,
}

var SteakIngredient = ingredients.Ingredient{
	ID:           uuid.New(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Steak",
	IsGlutenFree: true,
	CreatedBy:    CheddarLoverUser.ID,
}

var FriesIngredient = ingredients.Ingredient{
	ID:           uuid.New(),
	CreatedAt:    time.Now(),
	UpdatedAt:    time.Now(),
	DeletedAt:    gorm.DeletedAt{},
	Name:         "Fries",
	IsGlutenFree: false,
	CreatedBy:    CheddarLoverUser.ID,
}

var CheeseBurgerRecipies = recipes.Recipe{
	ID:        uuid.New(),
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

func WelshDatabase() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})

	if err != nil {
		log.Fatalln("db connection failed", err)
	}

	db.AutoMigrate(&users.User{}, &ingredients.Ingredient{}, &recipes.Recipe{})
	seed(db)
	return db
}

// Simple method to add some dummy data in the db
func seed(db *gorm.DB) {
	entities := []any{
		AdminUser, BasicUser, CheddarLoverUser,
		CheddarIngredient, BreadBunIngredient,
		CheeseBurgerRecipies,
	}

	for _, entity := range entities {
		db.Create(entity)
	}
}
