package model

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime/debug"
)

const appLogMaxSize = 5 << 20

// OpenAppLog rotates and opens the app log, installs it as slog default and as crash output for panics.
// proc tags every line, since the service and the UI process share the file.
func OpenAppLog(path, proc string) (io.Closer, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if st, err := os.Stat(path); err == nil && st.Size() > appLogMaxSize {
		_ = os.Rename(path, path+".1")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	// file first: io.MultiWriter stops at the first failing writer, and stderr is invalid in the Windows GUI build
	slog.SetDefault(slog.New(slog.NewTextHandler(io.MultiWriter(f, os.Stderr), nil)).With("proc", proc))
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		slog.Error("could not set crash output", "err", err)
	}
	return f, nil
}
