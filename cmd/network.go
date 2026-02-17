package cmd

import (
	"fmt"

	"difuse-cli/config"

	"github.com/spf13/cobra"
)

var setCmd = &cobra.Command{
	Use:   "set",
	Short: "Modify system configurations",
}

var setInterfaceCmd = &cobra.Command{
	Use:   "interface [name] [ip/cidr] [optional: netmask]",
	Short: "Configure logical interface IP",
	Args:  cobra.RangeArgs(2, 3),
	Run: func(cmd *cobra.Command, args []string) {
		iface := args[0]
		ip := args[1]
		mask := ""
		if len(args) == 3 {
			mask = args[2]
		}

		if err := config.SetInterfaceIP(iface, ip, mask); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		fmt.Println("Network configuration updated and reloaded.")
	},
}

func init() {
	rootCmd.AddCommand(setCmd)
	setCmd.AddCommand(setInterfaceCmd)
}
