package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"github.com/steeliron550-ui/agentmux/internal/agentsview"
	"github.com/steeliron550-ui/agentmux/internal/config"
	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/pty"
	"github.com/steeliron550-ui/agentmux/internal/server"
	"github.com/steeliron550-ui/agentmux/internal/state"
	"github.com/steeliron550-ui/agentmux/internal/store"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
	"github.com/steeliron550-ui/agentmux/internal/tree"
	"github.com/steeliron550-ui/agentmux/internal/webui"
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

	projects, err := config.LoadProjects(cfg.ProjectsTOMLPath)
	if err != nil {
		log.Printf("warning: load projects.toml (%s): %v", cfg.ProjectsTOMLPath, err)
		projects = &config.ProjectRegistry{ByName: make(map[string]config.ProjectInfo)}
	}

	dbPath := filepath.Join(cfg.DataDir, "state.db")
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("open sqlite store (%s): %v", dbPath, err)
	}
	defer func() {
		if cerr := st.Close(); cerr != nil {
			log.Printf("close store: %v", cerr)
		}
	}()

	tmuxClient := tmux.NewClient(cfg.TmuxSocket)
	avClient := agentsview.NewClient(cfg.AgentsViewURL, cfg.AVAuthToken)

	agyProv := provider.NewAGYProvider(provider.AGYOptions{
		MainDir:     cfg.AGYMainDir,
		ProfilesDir: cfg.AGYProfilesDir,
	})
	claudeProv := provider.NewClaudeProvider("")
	reg := provider.NewRegistry(agyProv, claudeProv)

	sm := state.NewMachine(st)
	builder := tree.NewBuilder(tmuxClient, avClient, st, reg, projects, sm)
	syncer := tree.NewContinuationSyncer(st, avClient, tmuxClient, reg, func(reason string) {
		sm.BroadcastTreeUpdated(reason)
	})
	builder.SetOnPendingCIDCallback(syncer.Trigger)

	ptyMgr := pty.NewManager(tmuxClient.Bin(), cfg.TmuxSocket)

	srv := server.New(server.Deps{
		AuthToken:           cfg.AuthToken,
		DataDir:             cfg.DataDir,
		AgentsViewPublicURL: cfg.AgentsViewPublicURL,
		Store:               st,
		Tmux:                tmuxClient,
		AV:                  avClient,
		Registry:            reg,
		Projects:            projects,
		Builder:             builder,
		Syncer:              syncer,
		StateMachine:        sm,
		PTYManager:          ptyMgr,
		WebUI:               webui.Handler(),
	})

	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("agentmux listening on http://%s (data_dir=%s)", cfg.ListenAddr, cfg.DataDir)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("http server error: %v", err)
	}
}
