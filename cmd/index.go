package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Index management commands",
	Long:  `Create and manage database indexes for better query performance`,
}

var createIndexCmd = &cobra.Command{
	Use:   "create [table] [column] [type]",
	Short: "Create an index on a table column",
	Long:  `Create an index on a table column. Types: btree, hash`,
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		tableName := args[0]
		columnName := args[1]
		indexType := args[2]

		// Validate index type
		validTypes := map[string]bool{
			"btree": true,
			"hash":  true,
		}

		if !validTypes[indexType] {
			color.Red("❌ Invalid index type. Use: btree or hash")
			return
		}

		err := db.CreateIndex(tableName, columnName, indexType)
		if err != nil {
			color.Red("❌ Error creating index: %v", err)
			return
		}

		indexName := fmt.Sprintf("%s_%s_idx", tableName, columnName)
		color.Green("✅ Index created successfully!")
		fmt.Printf("🔍 Index Name: %s\n", color.YellowString(indexName))
		fmt.Printf("📋 Table: %s\n", color.BlueString(tableName))
		fmt.Printf("📝 Column: %s\n", color.CyanString(columnName))
		fmt.Printf("🏗️  Type: %s\n", color.MagentaString(indexType))
	},
}

var listIndexesCmd = &cobra.Command{
	Use:   "list [table]",
	Short: "List all indexes for a table",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		tableName := args[0]
		stats := db.GetStats()

		tables, ok := stats["tables"].(map[string]interface{})
		if !ok {
			color.Red("❌ Error getting table information")
			return
		}

		tableInfo, exists := tables[tableName]
		if !exists {
			color.Red("❌ Table '%s' does not exist", tableName)
			return
		}

		tableData := tableInfo.(map[string]interface{})
		indexCount := tableData["indexes"].(int)

		fmt.Printf("🔍 Indexes for table '%s'\n", color.BlueString(tableName))
		fmt.Printf("═══════════════════════════\n\n")
		fmt.Printf("Total Indexes: %s\n", color.YellowString(fmt.Sprintf("%d", indexCount)))

		if indexCount == 0 {
			color.Yellow("📝 No indexes found. Create one with: index create %s [column] [type]", tableName)
		}

		color.Green("\n✅ Index listing completed")
	},
}

func init() {
	indexCmd.AddCommand(createIndexCmd)
	indexCmd.AddCommand(listIndexesCmd)
}
