package model

import (
	"context"
	"io"
	"time"
)

// LocalBackend runs and schedules pairs in this process.
type LocalBackend struct {
	Runs      *RunService
	Scheduler *Scheduler
}

func (b LocalBackend) Start() error { return b.Scheduler.Start() }

func (b LocalBackend) Run(ctx context.Context, pairID string, trigger Trigger, live io.Writer) error {
	return b.Runs.Run(ctx, pairID, trigger, live)
}

func (b LocalBackend) RunDraft(ctx context.Context, p Pair, live io.Writer) error {
	return b.Runs.RunDraft(ctx, p, live)
}

func (b LocalBackend) IsRunning(pairID string) bool { return b.Runs.IsRunning(pairID) }

func (b LocalBackend) Active() int { return b.Runs.Active() }

func (b LocalBackend) OnChange(fn RunListener) { b.Runs.OnChange(fn) }

func (b LocalBackend) Reload() error { return b.Scheduler.Reload() }

func (b LocalBackend) Next(pairID string) (time.Time, bool) { return b.Scheduler.Next(pairID) }

func (b LocalBackend) Shutdown() {
	b.Scheduler.Stop()
	b.Runs.CancelAll()
	// a run leaves Active() only after rclone exited and its log is closed
	for i := 0; i < 50 && b.Runs.Active() > 0; i++ {
		time.Sleep(100 * time.Millisecond)
	}
}
