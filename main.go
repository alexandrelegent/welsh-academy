package main

import (
	"gitlab.com/alegent/welsh-academy/tests"
	"log"

	"gitlab.com/alegent/welsh-academy/configurations"
)

func main() {
	db := configurations.WelshDatabase()
	defer configurations.CloseDatabase(db)
	server := configurations.WelshServer(db)
	// todo
	tests.Seed(db)

	if err := server.Run(); err != nil {
		log.Fatalln("server could not start", err)
	}
}
