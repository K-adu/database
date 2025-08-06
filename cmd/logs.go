package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var logsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Database log management",
	Long:  `View and manage database operation logs`,
}

var recentLogsCmd = &cobra.Command{
	Use:   "recent [count]",
	Short: "Show recent log entries",
	Run: func(cmd *cobra.Command, args []string) {
		count := 20 // default
		if len(args) > 0 {
			fmt.Sscanf(args[0], "%d", &count)
		}

		entries := db.Logger.GetRecentEntries(count)

		fmt.Printf("📋 Recent Log Entries (last %d)\n", count)
		fmt.Printf("══════════════════════════════════\n\n")

		for _, entry := range entries {
			levelColor := color.WhiteString
			switch entry.Level {
			case "INFO":
				levelColor = color.GreenString
			case "WARN":
				levelColor = color.YellowString
			case "ERROR":
				levelColor = color.RedString
			case "DEBUG":
				levelColor = color.CyanString
			}

			fmt.Printf("[%s] %s %s\n",
				levelColor(entry.Level),
				entry.Timestamp.Format("15:04:05.000"),
				entry.Message)

			if entry.Data != nil && len(entry.Data) > 0 {
				fmt.Printf("  Data: ")
				first := true
				for key, value := range entry.Data {
					if !first {
						fmt.Printf(", ")
					}
					fmt.Printf("%s=%v", color.BlueString(key), value)
					first = false
				}
				fmt.Printf("\n")
			}
			fmt.Printf("\n")
		}

		color.Green("✅ Log entries displayed")
	},
}

var filterLogsCmd = &cobra.Command{
	Use:   "filter [level]",
	Short: "Filter logs by level (INFO, WARN, ERROR, DEBUG)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		level := args[0]

		validLevels := map[string]bool{
			"INFO":  true,
			"WARN":  true,
			"ERROR": true,
			"DEBUG": true,
		}

		if !validLevels[level] {
			color.Red("❌ Invalid log level. Use: INFO, WARN, ERROR, or DEBUG")
			return
		}

		entries := db.Logger.FilterByLevel(level)

		fmt.Printf("📋 Log Entries - Level: %s (%d entries)\n",
			color.BlueString(level), len(entries))
		fmt.Printf("══════════════════════════════════════════\n\n")

		for _, entry := range entries {
			fmt.Printf("[%s] %s %s\n",
				color.BlueString(entry.Level),
				entry.Timestamp.Format("15:04:05.000"),
				entry.Message)

			if entry.Data != nil && len(entry.Data) > 0 {
				fmt.Printf("  Data: ")
				first := true
				for key, value := range entry.Data {
					if !first {
						fmt.Printf(", ")
					}
					fmt.Printf("%s=%v", color.CyanString(key), value)
					first = false
				}
				fmt.Printf("\n")
			}
			fmt.Printf("\n")
		}

		color.Green("✅ Filtered log entries displayed")
	},
}

var clearLogsCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear all log entries",
	Run: func(cmd *cobra.Command, args []string) {
		db.Logger.Clear()
		color.Green("✅ All log entries cleared")
		fmt.Printf("🧹 Log buffer has been reset\n")
	},
}

func init() {
	logsCmd.AddCommand(recentLogsCmd)
	logsCmd.AddCommand(filterLogsCmd)
	logsCmd.AddCommand(clearLogsCmd)
}
