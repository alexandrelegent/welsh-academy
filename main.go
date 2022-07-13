package main

import (
	"log"
	"time"

	"github.com/google/uuid"
	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/recipes"
	"gitlab.com/alegent/welsh-academy/users"
	"gitlab.com/alegent/welsh-academy/utils"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const (
	HashPass = 100
    // todo: potentially, make configurable
	HashSalt = "mysupersalt"
)

func main() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})

	if err != nil {
		log.Fatalln("db connection failed")
	}

	db.AutoMigrate(&users.User{}, &ingredients.Ingredient{}, &recipes.Recipe{})
	log.Println("debugging without go dap")
	seed(db)
}

func seed(db *gorm.DB) {
	user := users.User{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: gorm.DeletedAt{},
		Username:  "alegent",
		Password:  utils.MultipassHash(HashSalt + "passwd", HashPass),
		Role:      users.Admin,
	}

	ingredients := []ingredients.Ingredient{
		{
			ID:           uuid.New(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			DeletedAt:    gorm.DeletedAt{},
			Name:         "Cheddar",
			IsGlutenFree: true,
			CreatedBy:    user.ID,
		},
		{
			ID:           uuid.New(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			DeletedAt:    gorm.DeletedAt{},
			Name:         "Bread Bun",
			IsGlutenFree: false,
			CreatedBy:    user.ID,
		},
	}

	description := "A burger with cheese"
	recipe := recipes.Recipe{
		ID:          uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		DeletedAt:   gorm.DeletedAt{},
		Name:        "Cheese Burger",
		Description: &description,
		Ingredients: ingredients,
		CreatedBy:   user.ID,
	}

	db.Create(user)

	for _, ingredient := range ingredients {
		db.Create(ingredient)
	}

	db.Create(recipe)
}
