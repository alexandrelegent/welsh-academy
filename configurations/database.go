package configurations

import (
	"log"

	"gitlab.com/alegent/welsh-academy/ingredients"
	"gitlab.com/alegent/welsh-academy/recipes"
	"gitlab.com/alegent/welsh-academy/tests"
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

	db.Create(tests.AdminUser)
	db.Create(tests.BasicUser)
	db.Create(tests.CheddarLoverUser)
	db.Create(tests.CheddarIngredient)
	db.Create(tests.BreadBunIngredient)
	db.Create(tests.SteakIngredient)
	db.Create(tests.FriesIngredient)
	db.Create(tests.CheeseBurgerRecipies)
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
