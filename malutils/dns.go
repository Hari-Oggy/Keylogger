package malutils



import (
	"context"
	"fmt"
	"net"
	"time"
)

func Dns(domain string) {
	// Create a context with a timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Perform the DNS lookup with context.
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, domain)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Print the IP addresses.
	for _, ip := range ips {
		fmt.Println("IP address:", ip)
	}
}
