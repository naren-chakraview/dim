// Command brokerstub runs a local stand-in for the harness's token broker, for development
// and the docker compose overlay (M7.3). It is not the production broker.
//
//	BROKER_STUB_ADDR         listen address (default :8082)
//	BROKER_STUB_CREDENTIAL   the instance credential it accepts (required)
//	BROKER_STUB_CONNECTIONS  comma-separated connection names it knows
//	BROKER_STUB_REAUTH       comma-separated connections that need reconnecting
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/naren-chakraview/dim/internal/broker/stub"
)

func main() {
	cred := os.Getenv("BROKER_STUB_CREDENTIAL")
	if cred == "" {
		log.Fatal("BROKER_STUB_CREDENTIAL is required")
	}
	addr := os.Getenv("BROKER_STUB_ADDR")
	if addr == "" {
		addr = ":8082"
	}
	cfg := stub.Config{
		InstanceCredential: cred,
		Connections:        split(os.Getenv("BROKER_STUB_CONNECTIONS")),
		Reauth:             split(os.Getenv("BROKER_STUB_REAUTH")),
	}
	log.Printf("[INFO] broker stub listening on %s (connections %v, reauth %v)", addr, cfg.Connections, cfg.Reauth)
	log.Fatal(http.ListenAndServe(addr, stub.Handler(cfg)))
}

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
