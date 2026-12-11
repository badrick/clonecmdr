package model

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// sleepCheckInterval is how often the wall clock is compared to detect a system suspend.
const sleepCheckInterval = time.Minute

type Scheduler struct {
	pairs    *PairStore
	runs     *RunService
	stop     chan struct{}
	stopOnce sync.Once

	mu      sync.Mutex
	cron    *cron.Cron
	entries map[string]cron.EntryID
}

func NewScheduler(pairs *PairStore, runs *RunService) *Scheduler {
	return &Scheduler{pairs: pairs, runs: runs, stop: make(chan struct{}), cron: cron.New(), entries: map[string]cron.EntryID{}}
}

// Start begins scheduling; an error lists pairs whose schedule could not be registered.
func (s *Scheduler) Start() error {
	s.cron.Start()
	go s.watchSleep()
	return s.Reload()
}

// Stop prevents new scheduled runs; running jobs are not waited for.
func (s *Scheduler) Stop() {
	s.stopOnce.Do(func() {
		s.cron.Stop()
		close(s.stop)
	})
}

// Reload re-registers all enabled schedules from the pair store.
func (s *Scheduler) Reload() error {
	pairs, err := s.pairs.List()
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range s.entries {
		s.cron.Remove(id)
	}
	s.entries = map[string]cron.EntryID{}
	var errs []error
	for _, p := range pairs {
		if !p.Schedule.Enabled {
			continue
		}
		pairID := p.ID
		id, err := s.cron.AddFunc(p.Schedule.Cron, func() { s.runScheduled(pairID) })
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p.Name, err))
			continue
		}
		s.entries[pairID] = id
	}
	if len(errs) > 0 {
		slog.Error("some schedules could not be registered", "err", errors.Join(errs...))
	}
	return errors.Join(errs...)
}

func (s *Scheduler) Next(pairID string) (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id, ok := s.entries[pairID]
	if !ok {
		return time.Time{}, false
	}
	next := s.cron.Entry(id).Next
	return next, !next.IsZero()
}

// watchSleep detects a suspend by the wall clock jumping ahead; cron's timers do not advance while suspended.
func (s *Scheduler) watchSleep() {
	t := time.NewTicker(sleepCheckInterval)
	defer t.Stop()
	last := time.Now().Round(0) // Round(0) strips the monotonic clock so Sub compares wall time
	for {
		select {
		case <-s.stop:
			return
		case <-t.C:
		}
		now := time.Now().Round(0)
		if now.Sub(last) > 2*sleepCheckInterval {
			s.catchUp(last, now)
		}
		last = now
	}
}

// catchUp runs each schedule that was due between from and to once (unless cron already ran it) and re-registers all schedules.
func (s *Scheduler) catchUp(from, to time.Time) {
	var due []string
	s.mu.Lock()
	for pairID, id := range s.entries {
		e := s.cron.Entry(id)
		missed := e.Schedule.Next(from)
		if !missed.After(to) && e.Prev.Before(missed) {
			due = append(due, pairID)
		}
	}
	s.mu.Unlock()
	slog.Info("system sleep detected, catching up missed schedules", "from", from, "to", to, "pairs", due)
	if err := s.Reload(); err != nil {
		slog.Error("reload schedules after sleep", "err", err)
	}
	for _, pairID := range due {
		go s.runScheduled(pairID)
	}
}

func (s *Scheduler) runScheduled(pairID string) {
	if err := s.runs.Run(context.Background(), pairID, TriggerSchedule, nil); err != nil && !errors.Is(err, ErrAlreadyRunning) {
		slog.Error("scheduled run failed", "pair", pairID, "err", err)
	}
}

func ValidateCron(expr string) error {
	_, err := cron.ParseStandard(expr)
	return err
}

func NextRuns(expr string, n int) ([]time.Time, error) {
	sched, err := cron.ParseStandard(expr)
	if err != nil {
		return nil, err
	}
	runs := make([]time.Time, 0, n)
	t := time.Now()
	for range n {
		t = sched.Next(t)
		if t.IsZero() {
			break
		}
		runs = append(runs, t)
	}
	return runs, nil
}
