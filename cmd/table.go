package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var createTableCmd = &cobra.Command{
	Use:   "create-table [name] [schema]",
	Short: "Create a new table",
	Long:  `Create a new table with specified name and schema. Schema format: "col1:type1,col2:type2"`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		tableName := args[0]
		schemaStr := args[1]

		schema := parseSchema(schemaStr)
		if schema == nil {
			color.Red("❌ Invalid schema format. Use: col1:type1,col2:type2")
			return
		}

		err := db.CreateTable(tableName, schema)
		if err != nil {
			color.Red("❌ Error creating table: %v", err)
			return
		}

		color.Green("✅ Table '%s' created successfully!", tableName)

		// Display schema
		fmt.Println("\n📋 Schema:")
		for col, typ := range schema {
			fmt.Printf("  %s: %s\n", color.BlueString(col), color.CyanString(typ))
		}
	},
}

var insertCmd = &cobra.Command{
	Use:   "insert [table] [data]",
	Short: "Insert data into a table",
	Long:  `Insert data into a table. Data format: {"col1":"value1","col2":"value2"}`,
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		tableName := args[0]
		dataStr := args[1]

		var data map[string]interface{}
		err := json.Unmarshal([]byte(dataStr), &data)
		if err != nil {
			color.Red("❌ Invalid JSON data: %v", err)
			return
		}

		txnID, _ := cmd.Flags().GetString("transaction")

		rowID, err := db.Insert(tableName, data, txnID)
		if err != nil {
			color.Red("❌ Error inserting data: %v", err)
			return
		}

		color.Green("✅ Data inserted successfully!")
		fmt.Printf("🆔 Row ID: %s\n", color.YellowString(rowID))
		if txnID != "" {
			fmt.Printf("🔄 Transaction: %s\n", color.MagentaString(txnID))
		}
	},
}

var selectCmd = &cobra.Command{
	Use:   "select [table] [conditions]",
	Short: "Select data from a table",
	Long:  `Select data from a table with optional conditions. Conditions format: {"col1":"value1"}`,
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		tableName := args[0]

		var conditions map[string]interface{}
		if len(args) > 1 {
			err := json.Unmarshal([]byte(args[1]), &conditions)
			if err != nil {
				color.Red("❌ Invalid JSON conditions: %v", err)
				return
			}
		} else {
			conditions = make(map[string]interface{})
		}

		results, err := db.Select(tableName, conditions)
		if err != nil {
			color.Red("❌ Error selecting data: %v", err)
			return
		}

		color.Green("✅ Query executed successfully!")
		fmt.Printf("📊 Found %s rows:\n\n", color.YellowString(fmt.Sprintf("%d", len(results))))

		for i, row := range results {
			fmt.Printf("Row %d:\n", i+1)
			for col, value := range row {
				fmt.Printf("  %s: %v\n", color.BlueString(col), value)
			}
			fmt.Println()
		}
	},
}

func parseSchema(schemaStr string) map[string]string {
	schema := make(map[string]string)

	pairs := strings.Split(schemaStr, ",")
	for _, pair := range pairs {
		parts := strings.Split(strings.TrimSpace(pair), ":")
		if len(parts) != 2 {
			return nil
		}

		col := strings.TrimSpace(parts[0])
		typ := strings.TrimSpace(parts[1])

		// Validate type
		validTypes := map[string]bool{
			"string": true,
			"int":    true,
			"float":  true,
			"bool":   true,
		}

		if !validTypes[typ] {
			return nil
		}

		schema[col] = typ
	}

	return schema
}

func init() {
	insertCmd.Flags().StringP("transaction", "t", "", "Transaction ID to use for this operation")
}
