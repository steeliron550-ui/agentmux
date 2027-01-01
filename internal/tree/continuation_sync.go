package tree

import (
	"context"
	"time"

	"github.com/steeliron550-ui/agentmux/internal/agentsview"
	"github.com/steeliron550-ui/agentmux/internal/provider"
	"github.com/steeliron550-ui/agentmux/internal/store"
	"github.com/steeliron550-ui/agentmux/internal/tmux"
)

const (
	defaultSyncInterval = 3 * time.Second
	defaultSyncTimeout  = 10 * time.Minute
)

type ContinuationSyncer struct {
	store     *store.Store
	av        agentsview.Client
	tmux      tmux.Client
	registry  *provider.Registry
	onUpdate  func(reason string)
	interval  time.Duration
	timeout   time.Duration
	nowFn     func() time.Time
	triggerCh chan struct{}
}

func NewContinuationSyncer(
	st *store.Store,
	avClient agentsview.Client,
	tmuxClient tmux.Client,
	reg *provider.Registry,
	onUpdate func(reason string),
) *ContinuationSyncer {
	return &ContinuationSyncer{
		store:     st,
		av:        avClient,
		tmux:      tmuxClient,
		registry:  reg,
		onUpdate:  onUpdate,
		interval:  defaultSyncInterval,
		timeout:   defaultSyncTimeout,
		nowFn:     time.Now,
		triggerCh: make(chan struct{}, 1),
	}
}

func (s *ContinuationSyncer) SetNowFunc(fn func() time.Time) {
	if fn != nil {
		s.nowFn = fn
	}
}

func (s *ContinuationSyncer) Trigger() {
	select {
	case s.triggerCh <- struct{}{}:
	default:
	}
}

func (s *ContinuationSyncer) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = s.SyncOnce(ctx)
		case <-s.triggerCh:
			_ = s.SyncOnce(ctx)
		}
	}
}

func (s *ContinuationSyncer) SyncOnce(ctx context.Context) error {
	if s.store == nil {
		return nil
	}
	return nil
}
