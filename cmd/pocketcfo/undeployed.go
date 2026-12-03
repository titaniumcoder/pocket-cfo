package main

import (
	"context"
	"sync"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/buildinfo"
)

const undeployedCacheFor = 30 * time.Second

const undeployedLookupTimeout = 2 * time.Second

type commitCounter interface {
	CommitsSince(ctx context.Context, base string) (int, error)
}

type undeployedCache struct {
	mu    sync.Mutex
	at    time.Time
	count int
}

func (s *server) undeployedCommits(ctx context.Context) int {
	counter, ok := s.apiService().Store.(commitCounter)
	if !ok || buildinfo.Data.Commit == "" {
		return 0
	}
	s.undeployed.mu.Lock()
	defer s.undeployed.mu.Unlock()
	if time.Since(s.undeployed.at) < undeployedCacheFor {
		return s.undeployed.count
	}
	ctx, cancel := context.WithTimeout(ctx, undeployedLookupTimeout)
	defer cancel()
	count, err := counter.CommitsSince(ctx, buildinfo.Data.Commit)
	if err != nil {
		count = 0
	}
	s.undeployed.at, s.undeployed.count = time.Now(), count
	return count
}
