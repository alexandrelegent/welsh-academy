package configurations

import (
	"log"

	"gitlab.com/alegent/welsh-academy/constants"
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

	entities := []any{
		constants.AdminUser, constants.BasicUser, constants.CheddarLoverUser,
		constants.CheddarIngredient, constants.BreadBunIngredient, constants.SteakIngredient,
		constants.CheeseBurgerRecipies,
	}

	for _, entity := range entities {
		db.Create(entity)
	}

	return db
}

func CloseDatabase(db *gorm.DB) {
    sqldb, err := db.DB()

    if err != nil {
        log.Fatalln("could not retrieve sqlite db", err)
    }

    sqldb.Close()
}
