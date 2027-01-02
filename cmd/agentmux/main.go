package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/steeliron550-ui/agentmux/internal/config"
)

func main() {
	var (
		configPath = flag.String("config", "", "Path to agentmux config.toml")
		listenAddr = flag.String("listen", "", "Override HTTP listen address (e.g. 127.0.0.1:22180)")
		initToken  = flag.Bool("init-token", false, "Ensure auth_token exists in config, print it, and exit")
	)
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if *listenAddr != "" {
		cfg.ListenAddr = *listenAddr
	}

	generated, err := cfg.EnsureAuthToken()
	if err != nil {
		log.Fatalf("ensure auth token: %v", err)
	}
	if *initToken {
		fmt.Println(cfg.AuthToken)
		return
	}
	if generated {
		log.Printf("generated new auth_token in %s", cfg.ConfigPath)
	}
}
