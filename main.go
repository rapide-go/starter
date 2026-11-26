package main

import (
	"log"
	"os"

	"starter/bootstrap"
)

// main boots the Rapide application and dispatches built-in & custom Artisan commands.
func main() {
	app, err := bootstrap.Configure()
	if err != nil {
		log.Fatal(err)
	}
	if err := app.RunCLI(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
