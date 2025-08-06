package cmd

import (
	"demo_database/database"

	"github.com/spf13/cobra"
)

var demoCmd = &cobra.Command{
	Use:   "demo",
	Short: "Start SQL internals demonstration",
	Long: `Start the SQL internals demonstration mode where you can execute
real SQL commands and see every internal step from parsing to kernel calls.

Features:
- Execute real SQL commands: CREATE, INSERT, SELECT, UPDATE, DELETE
- See SQL parsing → planning → execution → kernel interactions
- Step-by-step from SQL to system calls
- Interactive PostgreSQL shell experience
- Complete kernel-level visibility including fork(), exec(), syscalls
- Perfect for master's level database education`,
	Run: func(cmd *cobra.Command, args []string) {
		// Start SQL internals demo directly
		sqlDemo := database.NewSQLDemoMode(db)
		sqlDemo.Start()
	},
}

func init() {
	rootCmd.AddCommand(demoCmd)
}
