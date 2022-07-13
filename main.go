package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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
	HashSalt = "9664661c-eafc-49a7-a4c0-1dbe3f8164d8"
)

func main() {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})

	if err != nil {
		log.Fatalln("db connection failed", err)
	}

	db.AutoMigrate(&users.User{}, &ingredients.Ingredient{}, &recipes.Recipe{})
	seed(db)

	server := gin.Default()

    server.POST("/users", users.NewUser)
	server.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status": "UP",
		})
	})

	if err := server.Run(); err != nil {
		log.Fatalln("server could not start", err)
	}
}

// Simple method to add some dummy data in the db
func seed(db *gorm.DB) {
	user := users.User{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		DeletedAt: gorm.DeletedAt{},
		Username:  "alegent",
		Password:  utils.MultipassHash(HashSalt+"passwd", HashPass),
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
