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

	if err := db.AutoMigrate(&users.User{}, &ingredients.Ingredient{}, &recipes.Recipe{}); err != nil {
		log.Fatalln("automigration failed", err)
	}

	db.Create(constants.AdminUser)
	db.Create(constants.BasicUser)
	db.Create(constants.CheddarLoverUser)
	db.Create(constants.CheddarIngredient)
	db.Create(constants.BreadBunIngredient)
	db.Create(constants.SteakIngredient)
	db.Create(constants.CheeseBurgerRecipies)
	return db
}

func CloseDatabase(db *gorm.DB) {
	sqldb, err := db.DB()

	if err != nil {
		log.Fatalln("could not retrieve sqlite db", err)
	}

	if err := sqldb.Close(); err != nil {
		log.Fatalln("could not close sqlite db", err)
	}
}
