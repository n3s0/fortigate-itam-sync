package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use: "version",
	Short: "Print the version number for fortigate-check",
	Long: `Print the version number for fortigate-check.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("FortiGate Checker (fortigate-check) v0.2")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
