package sysinfo

import (
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/DifuseHQ/go-uci"
)

// LogicalInterface represents a UCI-defined network interface
type LogicalInterface struct {
	Name      string
	Device    string
	IPAddress string
	Netmask   string
	Protocol  string
	Status    string
	HWMembers string
}

// GetLogicalInterfaces parses /etc/config/network for all interface sections
func GetLogicalInterfaces() ([]LogicalInterface, error) {
	u := uci.NewTree("/etc/config")
	if err := u.LoadConfig("network", true); err != nil {
		return nil, fmt.Errorf("uci load error: %v", err)
	}

	sections, err := u.GetSections("network", "interface")
	if err != nil {
		return nil, fmt.Errorf("no interface sections found: %v", err)
	}

	var results []LogicalInterface
	for _, secName := range sections {
		li := LogicalInterface{Name: secName}

		if ips, ok := u.Get("network", secName, "ipaddr"); ok && len(ips) > 0 {
			li.IPAddress = ips[0]
		}
		if masks, ok := u.Get("network", secName, "netmask"); ok && len(masks) > 0 {
			li.Netmask = masks[0]
		}
		if protos, ok := u.Get("network", secName, "proto"); ok && len(protos) > 0 {
			li.Protocol = protos[0]
		}
		if devs, ok := u.Get("network", secName, "device"); ok && len(devs) > 0 {
			li.Device = devs[0]
		} else if ifnames, ok := u.Get("network", secName, "ifname"); ok && len(ifnames) > 0 {
			li.Device = ifnames[0]
		}

		// Check kernel status and resolve DHCP IP from the interface
		if li.Device != "" {
			iface, err := net.InterfaceByName(li.Device)
			if err == nil {
				if iface.Flags&net.FlagUp != 0 {
					li.Status = "UP"
				} else {
					li.Status = "DOWN"
				}
				if li.IPAddress == "" {
					if addrs, err := iface.Addrs(); err == nil {
						for _, addr := range addrs {
							if ipNet, ok := addr.(*net.IPNet); ok {
								if ip4 := ipNet.IP.To4(); ip4 != nil {
									li.IPAddress = ip4.String()
									m := ipNet.Mask
									li.Netmask = fmt.Sprintf("%d.%d.%d.%d", m[0], m[1], m[2], m[3])
									break
								}
							}
						}
					}
				}
			} else {
				li.Status = "UNKNOWN"
			}

			li.HWMembers = bridgeMembers(li.Device)
		} else {
			li.Status = "VIRTUAL"
		}

		results = append(results, li)
	}

	return results, nil
}

// bridgeMembers returns a comma-separated list of physical ports in a bridge
// by reading /sys/class/net/<bridge>/brif/
func bridgeMembers(bridgeName string) string {
	path := fmt.Sprintf("/sys/class/net/%s/brif", bridgeName)
	entries, err := os.ReadDir(path)
	if err != nil {
		return ""
	}
	var members []string
	for _, e := range entries {
		members = append(members, e.Name())
	}
	return strings.Join(members, ", ")
}
