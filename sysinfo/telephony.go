package sysinfo

import (
	"fmt"
	"strings"

	"github.com/fiorix/go-eventsocket/eventsocket"
)

const (
	ESL_ADDR = "127.0.0.1:8021"
	ESL_PASS = "ClueCon"
)

func executeESLCommand(command string) (string, error) {
	// Connect to FreeSwitch
	c, err := eventsocket.Dial(ESL_ADDR, ESL_PASS)
	if err != nil {
		return "", fmt.Errorf("ESL Connection Error: %v", err)
	}
	defer c.Close()

	// Execute the API command (like fs_cli -x)
	ev, err := c.Send("api " + command)
	if err != nil {
		return "", err
	}

	return ev.Body, nil
}

func GetSipTrunks() ([][]string, error) {
	body, err := executeESLCommand("sofia status")
	if err != nil {
		return nil, err
	}

	var rows [][]string
	lines := strings.Split(body, "\n")
	for _, line := range lines {
		if strings.Contains(line, "gateway") {
			f := strings.Fields(line)
			if len(f) >= 3 {
				// Name, Status, Type
				rows = append(rows, []string{f[0], f[2], f[1]})
			}
		}
	}
	return rows, nil
}

func GetSipExtensions(onlineOnly bool) ([][]string, error) {
	body, err := executeESLCommand("sofia status profile internal reg")
	if err != nil {
		return nil, err
	}

	var rows [][]string
	lines := strings.Split(body, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.Contains(line, ";") {
			p := strings.Split(line, ";")
			if len(p) >= 4 {
				ext, user, addr := p[0], p[2], p[3]
				ip := "Unknown"
				if strings.Contains(addr, "@") {
					// Extracting IP from sip:user@IP:port
					atParts := strings.Split(addr, "@")
					if len(atParts) > 1 {
						ip = strings.Split(atParts[1], ":")[0]
					}
				}
				rows = append(rows, []string{ext, user, "Online", ip})
			}
		}
	}
	return rows, nil
}
