package presenter

import (
	"context"
	"io"
	"time"

	"clonecmdr/internal/model"
)

// Backend runs pairs and schedules them, in this process or in another one.
type Backend interface {
	// Start begins scheduling; an error lists pairs whose schedule could not be registered.
	Start() error
	Run(ctx context.Context, pairID string, trigger model.Trigger, live io.Writer) error
	RunDraft(ctx context.Context, p model.Pair, live io.Writer) error
	IsRunning(pairID string) bool
	Active() int
	OnChange(fn model.RunListener)
	Reload() error
	Next(pairID string) (time.Time, bool)
	// Shutdown stops scheduling, cancels active runs and waits briefly for them to end.
	Shutdown()
}
