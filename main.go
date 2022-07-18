package main

import (
	"log"

	"gitlab.com/alegent/welsh-academy/configurations"
)

func main() {
	// db := configurations.WelshDatabase()
	server := configurations.WelshServer()

	if err := server.Run(); err != nil {
		log.Fatalln("server could not start", err)
	}
}
