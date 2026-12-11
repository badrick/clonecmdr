package model

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"unicode"
)

type Rclone struct {
	Bin string
}

func NewRclone() Rclone {
	return Rclone{Bin: "rclone"}
}

// Version returns the first line of `rclone version`; an error means rclone is not usable.
func (r Rclone) Version(ctx context.Context) (string, error) {
	if _, err := exec.LookPath(r.Bin); err != nil {
		return "", fmt.Errorf("rclone not found in PATH: %w", err)
	}
	out, err := r.command(ctx, "version").Output()
	if err != nil {
		return "", fmt.Errorf("rclone version: %w", err)
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line), nil
}

func (r Rclone) ListRemotes(ctx context.Context) ([]string, error) {
	out, err := r.command(ctx, "listremotes").Output()
	if err != nil {
		return nil, fmt.Errorf("rclone listremotes: %w", err)
	}
	var remotes []string
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		if name := strings.TrimSuffix(strings.TrimSpace(sc.Text()), ":"); name != "" {
			remotes = append(remotes, name)
		}
	}
	return remotes, sc.Err()
}

// Exec returns the rclone exit code; err is only set if rclone could not run or ctx was cancelled.
func (r Rclone) Exec(ctx context.Context, args []string, out io.Writer) (int, error) {
	cmd := r.command(ctx, args...)
	cmd.Stdout = out
	cmd.Stderr = out
	err := cmd.Run()
	if ctx.Err() != nil {
		return -1, ctx.Err()
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode(), nil
	}
	if err != nil {
		return -1, err
	}
	return 0, nil
}

func (r Rclone) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, r.Bin, args...)
	hideWindow(cmd)
	return cmd
}

func buildArgs(p Pair, dryRun bool) []string {
	args := []string{string(p.Mode), p.Source.String(), p.Target.String()}
	var flagArgs []string
	for _, line := range p.Flags {
		flagArgs = append(flagArgs, splitFlag(line)...)
	}
	args = append(args, flagArgs...)
	if !hasVerbosity(flagArgs) {
		args = append(args, "-v")
	}
	for _, inc := range p.Includes {
		args = append(args, "--include", inc)
	}
	for _, exc := range p.Excludes {
		args = append(args, "--exclude", exc)
	}
	if p.Mode == ModeBisync && p.Resync {
		args = append(args, "--resync")
	}
	if dryRun {
		args = append(args, "--dry-run")
	}
	return args
}

// splitFlag splits a flag line at the first whitespace only, so values may contain spaces: "--filter + *.jpg".
func splitFlag(line string) []string {
	line = strings.TrimSpace(line)
	if line == "" {
		return nil
	}
	i := strings.IndexFunc(line, unicode.IsSpace)
	if i < 0 {
		return []string{line}
	}
	return []string{line[:i], strings.TrimSpace(line[i:])}
}

func hasVerbosity(flags []string) bool {
	for _, f := range flags {
		switch {
		case f == "-v", f == "-vv", f == "-q",
			strings.HasPrefix(f, "--verbose"),
			strings.HasPrefix(f, "--quiet"),
			strings.HasPrefix(f, "--log-level"):
			return true
		}
	}
	return false
}
