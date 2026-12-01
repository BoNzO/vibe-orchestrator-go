// vibe-m2-relay is mounted into a separate trusted sidecar. It has no provider
// key and can forward only the gateway's fixed routes to the controller host.
package main

import (
	"log"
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
	relay, err := gateway.NewFixedRelay("http://host.containers.internal:"+strconv.Itoa(port), nil)
	if err != nil {
		log.Fatal("relay: invalid trusted listener")
	}
	server := &http.Server{Addr: ":8080", Handler: relay, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(server.ListenAndServe())
}
