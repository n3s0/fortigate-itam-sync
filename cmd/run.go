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
		for _, conf := range config.Hosts {
			var firewallSerialNumber string
			var firewallHardware string
			var firewallFirmwareVersion string

			var netboxPlatform string
			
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

			netboxPlatforms, err := netbox.GetPlatforms(config.Netbox.Url, config.Netbox.ApiKey)
			if err != nil {
				fmt.Printf("%v\n", err)
			}

			for index, platform := range netboxPlatforms.Results {
				fmt.Printf(platform.Name)

				if index != netboxPlatforms.Count - 1 {
					if platform.Name == firewallFirmwareVersion {
						netboxPlatform = platform.Name
						break
					} else if index == netboxPlatforms.Count - 1 {
						fmt.Printf("Need to create netbox platform %s", firewallFirmwareVersion)
						break
					}
				}
			
				fmt.Printf("Firewall Info: %s (%s): %s\n", firewallHardware, firewallSerialNumber, firewallFirmwareVersion)
				
				fmt.Printf("Found matching netbox platfrom %s\n", netboxPlatform)
			}

		}
	},
}

func init() {
	rootCmd.AddCommand(runCmd)
}

