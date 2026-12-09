// vibe-m2-relay is mounted into a separate trusted sidecar. It has no provider
// key and can forward only the gateway's fixed routes to the controller host.
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func main() {
	port, err := strconv.Atoi(os.Getenv("VIBE_GATEWAY_PORT"))
	if err != nil || port < 1 || port > 65535 {
		log.Fatal("relay: invalid trusted gateway port")
	}
	if os.Getenv("VIBE_RELAY_PROBE") == "1" {
		// The probe runs on the same guest network as the relay and proves the
		// host gateway is reachable before any agent starts.
		conn, err := net.DialTimeout("tcp", "host.containers.internal:"+strconv.Itoa(port), 5*time.Second)
		if err != nil {
			fmt.Fprintln(os.Stderr, "relay: gateway unreachable:", err)
			os.Exit(3)
		}
		_ = conn.Close()
		if target := os.Getenv("VIBE_PROBE_RELAY"); target != "" {
			conn, err := net.DialTimeout("tcp", target+":8080", 5*time.Second)
			if err != nil {
				fmt.Fprintln(os.Stderr, "relay: sidecar unreachable:", err)
				os.Exit(4)
			}
			_ = conn.Close()
		}
		os.Exit(0)
	}
	relay, err := gateway.NewFixedRelayForIntent("http://host.containers.internal:"+strconv.Itoa(port), nil, os.Getenv("VIBE_INTENT_ID"))
	if err != nil {
		log.Fatal("relay: invalid trusted listener")
	}
	server := &http.Server{Addr: ":8080", Handler: relay, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(server.ListenAndServe())
}
