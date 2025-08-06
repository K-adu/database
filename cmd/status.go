package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show database status and statistics",
	Run: func(cmd *cobra.Command, args []string) {
		stats := db.GetStats()

		fmt.Printf("📊 Database Status\n")
		fmt.Printf("═══════════════════\n\n")

		fmt.Printf("Database Name: %s\n", color.BlueString(fmt.Sprintf("%v", stats["name"])))
		fmt.Printf("Tables: %s\n", color.GreenString(fmt.Sprintf("%v", stats["tables_count"])))
		fmt.Printf("Active Transactions: %s\n", color.YellowString(fmt.Sprintf("%v", stats["active_transactions"])))
		fmt.Printf("Total Transactions: %s\n", color.CyanString(fmt.Sprintf("%v", stats["total_transactions"])))
		fmt.Printf("WAL Entries: %s\n", color.MagentaString(fmt.Sprintf("%v", stats["wal_entries"])))
		fmt.Printf("Log Entries: %s\n", color.RedString(fmt.Sprintf("%v", stats["log_entries"])))

		// Table details
		if tables, ok := stats["tables"].(map[string]interface{}); ok && len(tables) > 0 {
			fmt.Printf("\n📋 Table Details:\n")
			for tableName, tableInfo := range tables {
				info := tableInfo.(map[string]interface{})
				fmt.Printf("  %s:\n", color.BlueString(tableName))
				fmt.Printf("    Rows: %s\n", color.GreenString(fmt.Sprintf("%v", info["rows"])))
				fmt.Printf("    Indexes: %s\n", color.YellowString(fmt.Sprintf("%v", info["indexes"])))

				if schema, ok := info["schema"].(map[string]string); ok {
					fmt.Printf("    Schema: ")
					first := true
					for col, typ := range schema {
						if !first {
							fmt.Printf(", ")
						}
						fmt.Printf("%s:%s", color.CyanString(col), color.MagentaString(typ))
						first = false
					}
					fmt.Printf("\n")
				}
				fmt.Printf("\n")
			}
		}

		color.Green("✅ Status retrieved successfully")
		fmt.Printf("\n💡 Use 'logs recent' to see recent activity\n")
		fmt.Printf("💡 Use 'wal status' to see WAL information\n")
		fmt.Printf("🌐 Web UI available at: http://localhost:8080\n")
	},
}
