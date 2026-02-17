package config

import (
	"fmt"
	"net"
	"os/exec"
	"strings"

	"github.com/DifuseHQ/go-uci"
)

func SetInterfaceIP(ifaceName, ipArg, maskArg string) error {
	var finalIP net.IP
	var finalMask string

	// --- 1. Validation Logic ---
	if strings.Contains(ipArg, "/") {
		ip, ipNet, err := net.ParseCIDR(ipArg)
		if err != nil {
			return fmt.Errorf("invalid CIDR: %v", err)
		}
		finalIP = ip
		m := ipNet.Mask
		finalMask = fmt.Sprintf("%d.%d.%d.%d", m[0], m[1], m[2], m[3])
	} else {
		finalIP = net.ParseIP(ipArg)
		if finalIP == nil {
			return fmt.Errorf("invalid IPv4: %s", ipArg)
		}
		if net.ParseIP(maskArg) == nil {
			return fmt.Errorf("invalid netmask: %s", maskArg)
		}
		finalMask = maskArg
	}

	// --- 2. Using the Stable Tree Interface ---
	u := uci.NewTree("/etc/config")
	if err := u.LoadConfig("network", true); err != nil {
		return fmt.Errorf("failed to load network: %v", err)
	}

	if err := u.SetType("network", ifaceName, "ipaddr", uci.TypeOption, finalIP.String()); err != nil {
		return fmt.Errorf("failed to set ipaddr: %v", err)
	}
	if err := u.SetType("network", ifaceName, "netmask", uci.TypeOption, finalMask); err != nil {
		return fmt.Errorf("failed to set netmask: %v", err)
	}

	// --- 3. Save and Commit ---
	if err := u.Commit(); err != nil {
		return fmt.Errorf("uci commit failed: %v", err)
	}

	// --- 4. Reload Network ---
	fmt.Printf("Updating %s to %s/%s\n", ifaceName, finalIP, finalMask)
	return exec.Command("/etc/init.d/network", "reload").Run()
}
