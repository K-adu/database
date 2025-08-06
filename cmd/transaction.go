package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var transactionCmd = &cobra.Command{
	Use:   "txn",
	Short: "Transaction management commands",
	Long:  `Manage database transactions - begin, commit, abort, and view status`,
}

var beginCmd = &cobra.Command{
	Use:   "begin",
	Short: "Begin a new transaction",
	Run: func(cmd *cobra.Command, args []string) {
		txnID := db.BeginTransaction()
		color.Green("✅ Transaction started!")
		fmt.Printf("🆔 Transaction ID: %s\n", color.YellowString(txnID))
		fmt.Printf("💡 Use this ID with other commands: --transaction %s\n", txnID)
	},
}

var commitCmd = &cobra.Command{
	Use:   "commit [transaction-id]",
	Short: "Commit a transaction",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		txnID := args[0]

		err := db.CommitTransaction(txnID)
		if err != nil {
			color.Red("❌ Error committing transaction: %v", err)
			return
		}

		color.Green("✅ Transaction %s committed successfully!", txnID)
	},
}

var txnStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show all transactions",
	Run: func(cmd *cobra.Command, args []string) {
		stats := db.GetStats()

		fmt.Printf("🔄 Transaction Status\n")
		fmt.Printf("═══════════════════\n\n")

		fmt.Printf("Active Transactions: %s\n", color.YellowString(fmt.Sprintf("%v", stats["active_transactions"])))
		fmt.Printf("Total Transactions: %s\n", color.BlueString(fmt.Sprintf("%v", stats["total_transactions"])))

		// Show transaction details (simplified)
		db.Logger.Log("INFO", "Transaction status queried", map[string]interface{}{
			"active": stats["active_transactions"],
			"total":  stats["total_transactions"],
		})

		color.Green("\n✅ Transaction status displayed")
	},
}

func init() {
	transactionCmd.AddCommand(beginCmd)
	transactionCmd.AddCommand(commitCmd)
	transactionCmd.AddCommand(txnStatusCmd)
}
