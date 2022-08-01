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
		log.Fatalln("auto migration failed", err)
	}

	insert := func(db *gorm.DB, entity any) {
		if db.Create(entity).Error != nil {
			log.Fatalln("error inserting entity", entity, err)
		}
	}

	insert(db, tests.AdminUser)
	insert(db, tests.BasicUser)
	insert(db, tests.CheddarLoverUser)
	insert(db, tests.CheddarIngredient)
	insert(db, tests.BreadBunIngredient)
	insert(db, tests.SteakIngredient)
	insert(db, tests.FriesIngredient)
	insert(db, tests.CheeseBurgerRecipe)
	insert(db, tests.SteakFriesRecipe)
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
