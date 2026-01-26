package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/n3s0/fortigate-itam-sync/http/fortios"
)

var runCmd = &cobra.Command{
	Use: "run",
	Short: "List the firewall names and URLs available in the config file.",
	Long: `List the firewall names and URLs available in the config file.`,
	Run: func(cmd *cobra.Command, args []string) {
		for _, configItem range config {
			sysStatus, _ := fortios.GetSystemStatus(configItem.Url, configItem.ApiKey)
			fmt.Printf(sysStatus)
		}
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}

func checkGeneralInfo() {

	fmt.Printf("Listing available firewalls from configuration.\n\n")
}

