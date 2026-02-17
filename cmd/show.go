package cmd

import (
	"difuse-cli/sysinfo"
	"difuse-cli/ui"
	"fmt"
	"github.com/spf13/cobra"
)

var withIP bool

var showCmd = &cobra.Command{
	Use:   "show",
	Short: "Display system information",
}

var interfacesCmd = &cobra.Command{
	Use:   "interfaces",
	Short: "List network interfaces",
	Run: func(cmd *cobra.Command, args []string) {
		ifaces, err := sysinfo.GetLogicalInterfaces()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		headers := []string{"LOGICAL", "IP ADDRESS", "NETMASK", "PROTOCOL", "HW PORTS", "STATUS"}
		var rows [][]string
		for _, i := range ifaces {
			ip := i.IPAddress
			if ip == "" {
				ip = "dynamic"
			}
			rows = append(rows, []string{i.Name, ip, i.Netmask, i.Protocol, i.HWMembers, i.Status})
		}
		ui.RenderTable(headers, rows)
	},
}

var telephonyCmd = &cobra.Command{
	Use:   "telephony",
	Short: "View telephony status",
	Run: func(cmd *cobra.Command, args []string) {
		trunks, _ := sysinfo.GetSipTrunks()
		exts, _ := sysinfo.GetSipExtensions(false)
		fmt.Printf("Telephony Summary:\n------------------\nTrunks: %d\nExtensions: %d\n", len(trunks), len(exts))
	},
}

var sipCmd = &cobra.Command{Use: "sip"}

var trunksCmd = &cobra.Command{
	Use: "trunks",
	Run: func(cmd *cobra.Command, args []string) {
		rows, _ := sysinfo.GetSipTrunks()
		ui.RenderTable([]string{"NAME", "STATUS", "TYPE"}, rows)
	},
}

var extensionsCmd = &cobra.Command{
	Use: "extensions",
	Run: func(cmd *cobra.Command, args []string) {
		online := len(args) > 0 && args[0] == "online"
		rows, _ := sysinfo.GetSipExtensions(online)
		ui.RenderTable([]string{"EXT", "USER", "STATUS", "IP"}, rows)
	},
}

func init() {
	rootCmd.AddCommand(showCmd)
	showCmd.AddCommand(interfacesCmd, telephonyCmd)
	telephonyCmd.AddCommand(sipCmd)
	sipCmd.AddCommand(trunksCmd, extensionsCmd)
	interfacesCmd.Flags().BoolVar(&withIP, "with-ip", false, "Show IPs")
}
