package main

import (
	"context"
	"errors"
	"io/fs"
	"sync"
	"time"

	"github.com/titaniumcoder/pocket-cfo/internal/buildinfo"
	"github.com/titaniumcoder/pocket-cfo/internal/schema/invoice"
	"github.com/titaniumcoder/pocket-cfo/internal/stats"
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

func (s *server) forgetWhatIsDeployed() {
	s.undeployed.mu.Lock()
	defer s.undeployed.mu.Unlock()
	s.undeployed.at = time.Time{}
}

const (
	movedIssued  = "issued"
	movedDeleted = "deleted"
)

func (s *server) draftsMovedInTheRepo(ctx context.Context, undeployed int, rows []stats.InvoiceRow) map[string]string {
	if undeployed == 0 || s.apiService().Store == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, undeployedLookupTimeout)
	defer cancel()
	moved := map[string]string{}
	for _, row := range rows {
		if row.State != "draft" {
			continue
		}
		inv, _, err := s.committedInvoice(ctx, row.Number)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			moved[row.Number] = movedDeleted
		case err == nil && inv.Status != invoice.InvoiceJsonStatusDraft:
			moved[row.Number] = movedIssued
		}
	}
	return moved
}
