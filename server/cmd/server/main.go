package main

import (
	"fmt"
	"os"
	"quizer-web/internal/api"
	"quizer-web/internal/cli"
	"quizer-web/internal/database"
	"strings"
	"time"
)

func main() {
	fmt.Println("Starting server...")
	fmt.Println("Waiting 0.5 seconds for the database to be ready...")
	time.Sleep(500 * time.Millisecond)

	database.OpenDatabaseConnections() // The database package will take care of the database variables
	var doCLI string = strings.ToLower(os.Getenv("DO_CLI"))

	switch doCLI {
	case "true", "":
		cli.Run() // Run the CLI interface
		return
	case "false":
		// fmt.Println("CLI mode is off. Nothing will happen.") // TODO: Implement server functionality here
		router := api.SetUpRouter()
		api.RunAPI(router)
	default:
		panic("Invalid value for DO_CLI environment variable. Expected 'true' or 'false', got: " + doCLI)
	}

	fmt.Println("Server is exiting.")
}
