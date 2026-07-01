package utils

import (
	"fmt"
	"math/rand"
	"net"
)

func GenerateCode() string {
	return fmt.Sprintf("%05d", rand.Intn(100000))
}

func GetLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "не найден"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "не найден"
}
