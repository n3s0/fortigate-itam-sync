package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/n3s0/fortigate-itam-sync/http/fortios"
	"github.com/n3s0/fortigate-itam-sync/http/netbox"
)

var runCmd = &cobra.Command{
	Use: "run",
	Short: "List the firewall names and URLs available in the config file.",
	Long: `List the firewall names and URLs available in the config file.`,
	Run: func(cmd *cobra.Command, args []string) {
		var firewallSerialNumber string
		var firewallHardware string
		var firewallFirmwareVersion string
		
		for _, conf := range config.Hosts {
			hardware, err := fortios.GetSystemStatus(conf.Url, conf.ApiKey)
			if err != nil {
				fmt.Printf("%v\n", err)
			}

			firewallHardware = fmt.Sprintf("Fortinet %s %s", hardware.Results.ModelName, hardware.Results.ModelNumber)
			firewallSerialNumber = fmt.Sprintf("%s", hardware.Serial)
			
			firmware, err := fortios.GetSystemFirmware(conf.Url, conf.ApiKey)
			if err != nil {
				fmt.Printf("%v\n", err)
			}

			if firmware.Results.Current.Maturity == "M" {
				firewallFirmwareVersion = fmt.Sprintf("FortiOS %s build%d (Mature)", firmware.Results.Current.Version, firmware.Results.Current.Build)
			} else {
				firewallFirmwareVersion = fmt.Sprintf("FortiOS %s build%d", firmware.Results.Current.Version, firmware.Results.Current.Build)
			}

			fmt.Printf("%s (%s) - %s\n", firewallHardware, firewallSerialNumber, firewallFirmwareVersion)


		}
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}

