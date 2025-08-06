package cmd

import (
	"demo_database/database"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Global database instance
var db *database.Database

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "demo_database",
	Short: "An in-memory database with SQL internals demonstration",
	Long: `Demo Database is an educational in-memory database that demonstrates
PostgreSQL internals from SQL parsing to kernel system calls.

Perfect for understanding database architecture at the deepest level.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	// Initialize the global database
	db = database.NewDatabase("demo_db")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(createTableCmd)
	rootCmd.AddCommand(insertCmd)
	rootCmd.AddCommand(selectCmd)
	rootCmd.AddCommand(transactionCmd)
	rootCmd.AddCommand(indexCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(walCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(demoCmd)
}
