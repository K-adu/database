package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var walCmd = &cobra.Command{
	Use:   "wal",
	Short: "Write-Ahead Log management",
	Long:  `Manage and view Write-Ahead Log entries for crash recovery and durability`,
}

var walStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show WAL status and recent entries",
	Run: func(cmd *cobra.Command, args []string) {
		entries := db.WAL.GetEntries()

		fmt.Printf("📝 Write-Ahead Log Status\n")
		fmt.Printf("═══════════════════════════\n\n")

		fmt.Printf("Total Entries: %s\n", color.GreenString(fmt.Sprintf("%d", len(entries))))

		if len(entries) > 0 {
			lastEntry := entries[len(entries)-1]
			fmt.Printf("Last LSN: %s\n", color.YellowString(fmt.Sprintf("%d", lastEntry.LSN)))
			fmt.Printf("Last Operation: %s\n", color.BlueString(lastEntry.Type))
			fmt.Printf("Last Timestamp: %s\n", color.CyanString(lastEntry.Timestamp.Format("2006-01-02 15:04:05")))
		}

		color.Green("\n✅ WAL status retrieved")
	},
}

var walEntriesCmd = &cobra.Command{
	Use:   "entries [count]",
	Short: "Show recent WAL entries",
	Run: func(cmd *cobra.Command, args []string) {
		count := 10 // default
		if len(args) > 0 {
			fmt.Sscanf(args[0], "%d", &count)
		}

		entries := db.WAL.GetEntries()

		fmt.Printf("📝 Recent WAL Entries (last %d)\n", count)
		fmt.Printf("════════════════════════════════\n\n")

		start := len(entries) - count
		if start < 0 {
			start = 0
		}

		for i := start; i < len(entries); i++ {
			entry := entries[i]
			fmt.Printf("LSN %s: %s\n",
				color.YellowString(fmt.Sprintf("%d", entry.LSN)),
				color.BlueString(entry.Type))

			if entry.Table != "" {
				fmt.Printf("  Table: %s\n", color.CyanString(entry.Table))
			}
			if entry.RowID != "" {
				fmt.Printf("  Row ID: %s\n", color.MagentaString(entry.RowID))
			}
			if entry.TxnID != "" {
				fmt.Printf("  Transaction: %s\n", color.GreenString(entry.TxnID))
			}

			fmt.Printf("  Time: %s\n", entry.Timestamp.Format("15:04:05.000"))
			fmt.Printf("\n")
		}

		color.Green("✅ WAL entries displayed")
	},
}

var walCheckpointCmd = &cobra.Command{
	Use:   "checkpoint",
	Short: "Create a WAL checkpoint",
	Run: func(cmd *cobra.Command, args []string) {
		err := db.WAL.Checkpoint()
		if err != nil {
			color.Red("❌ Error creating checkpoint: %v", err)
			return
		}

		color.Green("✅ WAL checkpoint created successfully!")
		fmt.Printf("💾 Checkpoint ensures data durability\n")
	},
}

func init() {
	walCmd.AddCommand(walStatusCmd)
	walCmd.AddCommand(walEntriesCmd)
	walCmd.AddCommand(walCheckpointCmd)
}
