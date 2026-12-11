package model

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrAlreadyRunning = errors.New("pair is already running")

type Trigger string

const (
	TriggerManual   Trigger = "manual"
	TriggerDryRun   Trigger = "dry-run"
	TriggerSchedule Trigger = "schedule"
)

// ExitError reports that rclone ran but exited with a non-zero code.
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("exit code %d", e.Code)
}

type RunEvent struct {
	PairID  string
	Trigger Trigger
	Running bool
	Err     error // result of a finished run; nil = success
}

type RunListener func(e RunEvent)

type RunService struct {
	rclone   Rclone
	pairs    *PairStore
	settings *SettingsStore
	logs     *LogStore

	mu        sync.Mutex
	running   map[string]context.CancelFunc
	listeners []RunListener
}

func NewRunService(rclone Rclone, pairs *PairStore, settings *SettingsStore, logs *LogStore) *RunService {
	return &RunService{
		rclone:   rclone,
		pairs:    pairs,
		settings: settings,
		logs:     logs,
		running:  map[string]context.CancelFunc{},
	}
}

func (s *RunService) OnChange(fn RunListener) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, fn)
}

// Run executes a saved pair; live (optional) receives the output in addition to the log file.
// A non-zero rclone exit is returned as *ExitError.
func (s *RunService) Run(ctx context.Context, pairID string, trigger Trigger, live io.Writer) error {
	p, err := s.pairs.Get(pairID)
	if err != nil {
		return err
	}
	return s.run(ctx, p, trigger, live, true)
}

// RunDraft dry-runs an unsaved pair; it is only logged if the pair already has an ID.
func (s *RunService) RunDraft(ctx context.Context, p Pair, live io.Writer) error {
	return s.run(ctx, p, TriggerDryRun, live, p.ID != "")
}

func (s *RunService) IsRunning(pairID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.running[pairID]
	return ok
}

func (s *RunService) Active() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.running)
}

func (s *RunService) CancelAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, cancel := range s.running {
		cancel()
	}
}

// run guards against parallel runs of a pair and notifies listeners around execute.
func (s *RunService) run(ctx context.Context, p Pair, trigger Trigger, live io.Writer, logged bool) error {
	key := p.ID
	if key == "" {
		key = "draft-" + NewID()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if !s.begin(key, cancel) {
		if trigger == TriggerSchedule {
			s.logSkipped(p)
		}
		return ErrAlreadyRunning
	}
	err := s.execute(ctx, p, trigger, live, logged)
	s.end(key)
	if p.ID != "" {
		s.notify(RunEvent{PairID: p.ID, Trigger: trigger, Err: err})
	}
	return err
}

// execute creates the log, runs rclone and finishes the log; the log is closed when it returns.
func (s *RunService) execute(ctx context.Context, p Pair, trigger Trigger, live io.Writer, logged bool) error {
	dryRun := trigger == TriggerDryRun
	var entry LogEntry
	var writers []io.Writer
	if logged {
		f, created, err := s.logs.Create(p.ID, trigger)
		if err != nil {
			slog.Error("could not create run log", "pair", p.Name, "trigger", trigger, "err", err)
			return err
		}
		defer f.Close()
		entry = created
		writers = append(writers, f)
	}
	// after Create, so listeners see the new log as the newest one
	if p.ID != "" {
		s.notify(RunEvent{PairID: p.ID, Trigger: trigger, Running: true})
	}
	if live != nil {
		writers = append(writers, live)
	}
	out := io.MultiWriter(writers...)

	args := buildArgs(p, dryRun)
	started := time.Now()
	slog.Info("run started", "pair", p.Name, "trigger", trigger)
	s.writeHeader(out, p, trigger, args, started)

	code, execErr := s.rclone.Exec(ctx, args, out)
	duration := time.Since(started)
	err := execErr
	if err == nil && code != 0 {
		err = &ExitError{Code: code}
	}

	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelWarn
	}
	slog.Log(ctx, level, "run finished", "pair", p.Name, "trigger", trigger, "exit", code,
		"duration", duration.Round(100*time.Millisecond), "err", execErr)
	writeFooter(out, code, execErr, duration)

	if err == nil && !dryRun && p.Resync && p.ID != "" {
		if resyncErr := s.clearResync(p.ID); resyncErr != nil {
			slog.Error("could not reset resync", "pair", p.Name, "err", resyncErr)
			fmt.Fprintf(out, "# warning: could not reset resync: %v\n", resyncErr)
		}
	}
	if logged {
		s.finishLog(p, entry, err)
	}
	return err
}

func (s *RunService) writeHeader(out io.Writer, p Pair, trigger Trigger, args []string, started time.Time) {
	fmt.Fprintf(out, "# clonecmdr run\n# pair:    %s (%s)\n# trigger: %s\n# started: %s\n# command: %s %s\n",
		p.Name, p.ID, trigger, started.Format(time.RFC3339), s.rclone.Bin, quoteArgs(args))
}

// finishLog records the final status and prunes old logs of the pair.
func (s *RunService) finishLog(p Pair, entry LogEntry, runErr error) {
	status := RunStatusOK
	if runErr != nil {
		status = RunStatusFailed
	}
	if err := s.logs.Finish(entry, status); err != nil {
		slog.Error("could not write run metadata", "pair", p.Name, "err", err)
	}
	if st, err := s.settings.Load(); err == nil {
		_ = s.logs.Prune(p.ID, st.LogRetention)
	}
}

func (s *RunService) logSkipped(p Pair) {
	text := fmt.Sprintf("# clonecmdr run\n# pair:    %s (%s)\n# trigger: %s\n# started: %s\n# skipped: the previous run was still in progress\n",
		p.Name, p.ID, TriggerSchedule, time.Now().Format(time.RFC3339))
	slog.Warn("scheduled run skipped, previous run still in progress", "pair", p.Name)
	if err := s.logs.WriteSkipped(p.ID, text); err != nil {
		slog.Error("could not write skip log", "pair", p.Name, "err", err)
	}
	// lets listeners refresh, e.g. the next run time
	s.notify(RunEvent{PairID: p.ID, Trigger: TriggerSchedule, Err: ErrAlreadyRunning})
}

func (s *RunService) clearResync(pairID string) error {
	p, err := s.pairs.Get(pairID)
	if err != nil {
		return err
	}
	p.Resync = false
	_, err = s.pairs.Save(p)
	return err
}

func (s *RunService) begin(key string, cancel context.CancelFunc) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.running[key]; ok {
		return false
	}
	s.running[key] = cancel
	return true
}

func (s *RunService) end(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.running, key)
}

func (s *RunService) notify(e RunEvent) {
	s.mu.Lock()
	listeners := append([]RunListener(nil), s.listeners...)
	s.mu.Unlock()
	for _, fn := range listeners {
		fn(e)
	}
}

// writeFooter writes the exit code always and execErr only when rclone could not run or was cancelled.
func writeFooter(out io.Writer, code int, execErr error, duration time.Duration) {
	fmt.Fprintf(out, "# finished: %s (duration %s)\n", time.Now().Format(time.RFC3339), duration.Round(100*time.Millisecond))
	if execErr != nil {
		fmt.Fprintf(out, "# error: %v\n", execErr)
	}
	fmt.Fprintf(out, "# exit code: %d\n", code)
}

func quoteArgs(args []string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\"'") {
			a = strconv.Quote(a)
		}
		quoted[i] = a
	}
	return strings.Join(quoted, " ")
}
