package model

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	logExt       = ".log"
	metaExt      = ".json"
	logReadLimit = 1 << 20
)

type RunType string

const (
	RunTypeRun    RunType = "run"
	RunTypeDryRun RunType = "dry-run"
)

type RunTrigger string

const (
	RunTriggerManual    RunTrigger = "manual"
	RunTriggerScheduled RunTrigger = "scheduled"
)

type RunStatus string

const (
	RunStatusRunning RunStatus = "running"
	RunStatusOK      RunStatus = "ok"
	RunStatusFailed  RunStatus = "failed" // non-zero exit, error or cancelled
	RunStatusSkipped RunStatus = "skipped"
)

// RunMeta is the content of <runID>.json.
type RunMeta struct {
	Started time.Time  `json:"started"`
	Ended   time.Time  `json:"ended,omitzero"`
	Type    RunType    `json:"type"`
	Trigger RunTrigger `json:"trigger"`
	Status  RunStatus  `json:"status"`
}

// LogEntry is one run; its files are <ID>.log and <ID>.json.
type LogEntry struct {
	PairID string
	ID     string
	RunMeta
}

type LogStore struct {
	dir string
}

func NewLogStore(dir string) *LogStore {
	return &LogStore{dir: dir}
}

func (l *LogStore) Create(pairID string, trigger Trigger) (*os.File, LogEntry, error) {
	dir, err := l.pairDir(pairID)
	if err != nil {
		return nil, LogEntry{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, LogEntry{}, err
	}
	e := LogEntry{PairID: pairID, ID: NewID(), RunMeta: RunMeta{Started: time.Now(), Type: RunTypeRun, Trigger: RunTriggerManual, Status: RunStatusRunning}}
	switch trigger {
	case TriggerDryRun:
		e.Type = RunTypeDryRun
	case TriggerSchedule:
		e.Trigger = RunTriggerScheduled
	}
	f, err := os.OpenFile(filepath.Join(dir, e.ID+logExt), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, LogEntry{}, err
	}
	if err := writeJSON(filepath.Join(dir, e.ID+metaExt), e.RunMeta); err != nil {
		f.Close()
		return nil, LogEntry{}, err
	}
	return f, e, nil
}

// Finish records the end time and final status of a run created by Create.
func (l *LogStore) Finish(e LogEntry, status RunStatus) error {
	dir, err := l.pairDir(e.PairID)
	if err != nil {
		return err
	}
	e.Ended, e.Status = time.Now(), status
	return writeJSON(filepath.Join(dir, e.ID+metaExt), e.RunMeta)
}

func (l *LogStore) WriteSkipped(pairID, text string) error {
	dir, err := l.pairDir(pairID)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	id, now := NewID(), time.Now()
	if err := os.WriteFile(filepath.Join(dir, id+logExt), []byte(text), 0o600); err != nil {
		return err
	}
	return writeJSON(filepath.Join(dir, id+metaExt), RunMeta{Started: now, Ended: now, Type: RunTypeRun, Trigger: RunTriggerScheduled, Status: RunStatusSkipped})
}

// List returns the log entries of a pair, newest first.
func (l *LogStore) List(pairID string) ([]LogEntry, error) {
	dir, files, err := l.metaFiles(pairID)
	if err != nil {
		return nil, err
	}
	var entries []LogEntry
	for _, f := range files {
		e := LogEntry{PairID: pairID, ID: strings.TrimSuffix(f.Name(), metaExt)}
		if err := readJSON(filepath.Join(dir, f.Name()), &e.RunMeta); err != nil {
			continue
		}
		entries = append(entries, e)
	}
	slices.SortFunc(entries, func(a, b LogEntry) int {
		if c := b.Started.Compare(a.Started); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	return entries, nil
}

// Latest returns the newest entry that is not skipped; false if there is none.
// It reads metadata files by modification time, which matches start order since runs of a pair never overlap.
func (l *LogStore) Latest(pairID string) (LogEntry, bool, error) {
	dir, files, err := l.metaFiles(pairID)
	if err != nil {
		return LogEntry{}, false, err
	}
	type metaFile struct {
		id      string
		modTime time.Time
	}
	var metas []metaFile
	for _, f := range files {
		info, err := f.Info()
		if err != nil {
			continue
		}
		metas = append(metas, metaFile{id: strings.TrimSuffix(f.Name(), metaExt), modTime: info.ModTime()})
	}
	slices.SortFunc(metas, func(a, b metaFile) int { return b.modTime.Compare(a.modTime) })
	for _, m := range metas {
		e := LogEntry{PairID: pairID, ID: m.id}
		if err := readJSON(filepath.Join(dir, m.id+metaExt), &e.RunMeta); err != nil {
			continue
		}
		if e.Status != RunStatusSkipped {
			return e, true, nil
		}
	}
	return LogEntry{}, false, nil
}

// Read returns the log content; logs larger than logReadLimit are cut to their tail with a note on top.
func (l *LogStore) Read(e LogEntry) (string, error) {
	dir, err := l.pairDir(e.PairID)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, e.ID+logExt)
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", err
	}
	if st.Size() <= logReadLimit {
		data, err := io.ReadAll(f)
		return string(data), err
	}
	buf := make([]byte, logReadLimit)
	n, err := f.ReadAt(buf, st.Size()-logReadLimit)
	if err != nil && err != io.EOF {
		return "", err
	}
	tail := buf[:n]
	if i := bytes.IndexByte(tail, '\n'); i >= 0 {
		tail = tail[i+1:]
	}
	return fmt.Sprintf("... showing last %s of %s, full log: %s\n\n%s", megabytes(int64(len(tail))), megabytes(st.Size()), path, tail), nil
}

// Prune keeps the newest keep logs of a pair; keep <= 0 keeps all.
func (l *LogStore) Prune(pairID string, keep int) error {
	if keep <= 0 {
		return nil
	}
	dir, err := l.pairDir(pairID)
	if err != nil {
		return err
	}
	entries, err := l.List(pairID)
	if err != nil || len(entries) <= keep {
		return err
	}
	var errs []error
	for _, e := range entries[keep:] {
		errs = append(errs, os.Remove(filepath.Join(dir, e.ID+metaExt)), os.Remove(filepath.Join(dir, e.ID+logExt)))
	}
	return errors.Join(errs...)
}

func (l *LogStore) DeleteAll(pairID string) error {
	dir, err := l.pairDir(pairID)
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}

func (l *LogStore) pairDir(pairID string) (string, error) {
	if pairID == "" || pairID != filepath.Base(pairID) || pairID == "." || pairID == ".." {
		return "", fmt.Errorf("invalid pair id %q", pairID)
	}
	return filepath.Join(l.dir, pairID), nil
}

// metaFiles returns the pair's log dir and its metadata files; none if the dir does not exist.
func (l *LogStore) metaFiles(pairID string) (string, []fs.DirEntry, error) {
	dir, err := l.pairDir(pairID)
	if err != nil {
		return "", nil, err
	}
	files, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return dir, nil, nil
	}
	if err != nil {
		return "", nil, err
	}
	return dir, slices.DeleteFunc(files, func(f fs.DirEntry) bool {
		return f.IsDir() || !strings.HasSuffix(f.Name(), metaExt)
	}), nil
}

func megabytes(n int64) string {
	return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
}
