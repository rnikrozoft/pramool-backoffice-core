package main

import (
	"net"
	"strings"
)

func corsAllowDevLAN(origin string) bool {
	if !strings.HasPrefix(origin, "http://") && !strings.HasPrefix(origin, "https://") {
		return false
	}
	hostPort := strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://")
	host, _, err := net.SplitHostPort(hostPort)
	if err != nil {
		host = hostPort
	}
	switch host {
	case "localhost", "127.0.0.1":
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsPrivate() || ip.IsLoopback())
}
