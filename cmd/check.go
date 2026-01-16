package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use: "check",
	Short: "List the firewall names and URLs available in the config file.",
	Long: `List the firewall names and URLs available in the config file.`,
	Run: func(cmd *cobra.Command, args []string) {
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func checkGeneralInfo() {

	fmt.Printf("Listing available firewalls from configuration.\n\n")
	lw.Render()
}

