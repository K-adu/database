package main

import (
	"demo_database/cmd"
	"demo_database/database"
)

// Global database instance
var db *database.Database

func main() {
	// Initialize the database
	db = database.NewDatabase("demo_db")

	// Execute CLI commands
	cmd.Execute()
}
