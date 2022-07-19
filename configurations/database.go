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
	newUser := func(id, username, password string, role users.Role) users.User {
		return users.User{
			ID:        uuid.MustParse(id),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			DeletedAt: gorm.DeletedAt{},
			Username:  username,
			Password:  password,
			Role:      role,
		}
	}

	admin := newUser(AdminID, AdminUsername, Password, users.Admin)

	db.Create(admin)
	db.Create(newUser(CheddarLoverID, CheddarLoverUsername, Password, users.CheddarLover))
	db.Create(newUser(BasicID, BasicUsername, Password, users.Basic))

	ingredients := []ingredients.Ingredient{
		{
			ID:           uuid.New(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			DeletedAt:    gorm.DeletedAt{},
			Name:         "Cheddar",
			IsGlutenFree: true,
			CreatedBy:    admin.ID,
		},
		{
			ID:           uuid.New(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			DeletedAt:    gorm.DeletedAt{},
			Name:         "Bread Bun",
			IsGlutenFree: false,
			CreatedBy:    admin.ID,
		},
	}

	for _, ingredient := range ingredients {
		db.Create(ingredient)
	}

	recipe := recipes.Recipe{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: gorm.DeletedAt{},
		Name:      "Cheese Burger",
		Description: func() *string {
			description := "A burger with cheese"
			return &description
		}(),
		Ingredients: ingredients,
		CreatedBy:   admin.ID,
	}

	db.Create(recipe)
}
