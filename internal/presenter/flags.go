package presenter

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"clonecmdr/internal/model"
)

type FlagValue int

const (
	ValueNone     FlagValue = iota // boolean switch: "--checksum"
	ValueInt                       // "--transfers 8", value > 0
	ValueSize                      // "--max-size 100M" or "off"
	ValueDuration                  // "--max-age 7d", "1h30m" or "off"
	ValueBwLimit                   // "--bwlimit 10M" or a timetable such as "08:00,512k 19:00,off"
	ValueChoice                    // one of Options
	ValueText                      // "--backup-dir remote:old", "--suffix .bak"
)

type FlagDef struct {
	Name        string
	Value       FlagValue
	Options     []string // ValueChoice only
	Default     string   // prefilled in the value input
	AllowZero   bool     // ValueInt only
	Description string
	Modes       []model.Mode // nil = all modes
}

// Hint describes the expected value format, e.g. "<int>".
func (d FlagDef) Hint() string {
	switch d.Value {
	case ValueInt:
		return "<int>"
	case ValueSize:
		return "<size>"
	case ValueDuration:
		return "<duration>"
	case ValueBwLimit:
		return "<bwlimit>"
	case ValueChoice:
		return "<" + strings.Join(d.Options, "|") + ">"
	case ValueText:
		return "<text>"
	}
	return ""
}

func (d FlagDef) AllowedIn(mode model.Mode) bool {
	return d.Modes == nil || slices.Contains(d.Modes, mode)
}

var (
	syncOnly   = []model.Mode{model.ModeSync}
	bisyncOnly = []model.Mode{model.ModeBisync}
)

// FlagCatalog is sorted by Name.
var FlagCatalog = []FlagDef{
	{Name: "--backup-dir", Value: ValueText, Description: "Move files that would be overwritten or deleted into this directory instead (e.g. remote:old). Must be on the same remote as the target."},
	{Name: "--bwlimit", Value: ValueBwLimit, Default: "10M", Description: "Limit the bandwidth in bytes/s (e.g. 10M), or use a timetable such as \"08:00,512k 19:00,off\"."},
	{Name: "--check-access", Description: "Abort the bisync if the RCLONE_TEST check files are missing on either side. Protects against syncing against an unmounted or empty path.", Modes: bisyncOnly},
	{Name: "--check-first", Description: "Do all checks before starting any transfers. Useful with slow or rate-limited remotes."},
	{Name: "--checkers", Value: ValueInt, Default: "8", Description: "Number of files compared in parallel."},
	{Name: "--checksum", Description: "Compare files by checksum and size instead of modification time and size."},
	{Name: "--compare", Value: ValueText, Default: "size,modtime", Description: "Comma-separated list of what bisync compares: size, modtime, checksum.", Modes: bisyncOnly},
	{Name: "--conflict-loser", Value: ValueChoice, Options: []string{"num", "pathname", "delete"}, Default: "num", Description: "What happens to the losing version of a conflict: numbered copy, renamed by path, or deleted.", Modes: bisyncOnly},
	{Name: "--conflict-resolve", Value: ValueChoice, Options: []string{"none", "newer", "older", "larger", "smaller", "path1", "path2"}, Default: "newer", Description: "Which version wins automatically when a file changed on both sides.", Modes: bisyncOnly},
	{Name: "--copy-links", Description: "Follow symlinks and copy the files they point to."},
	{Name: "--create-empty-src-dirs", Description: "Also create empty directories from the source on the target."},
	{Name: "--delete-after", Description: "Delete files on the target after all transfers are done (default behaviour).", Modes: syncOnly},
	{Name: "--delete-before", Description: "Delete files on the target before transferring. Frees space first, but deletes even if the transfer fails.", Modes: syncOnly},
	{Name: "--delete-during", Description: "Delete files on the target while transferring.", Modes: syncOnly},
	{Name: "--delete-excluded", Description: "Also delete excluded files on the target.", Modes: syncOnly},
	{Name: "--exclude-if-present", Value: ValueText, Default: ".nobackup", Description: "Skip directories that contain a file with this name."},
	{Name: "--fast-list", Description: "Use fewer API calls for listing at the cost of more memory. Speeds up some remotes (e.g. S3, Drive)."},
	{Name: "--ignore-case", Description: "Ignore case in include and exclude patterns."},
	{Name: "--ignore-existing", Description: "Skip all files that already exist on the target, even if they differ."},
	{Name: "--ignore-size", Description: "Ignore the size when comparing; use modification time or checksum only."},
	{Name: "--ignore-times", Description: "Transfer all files, regardless of modification time and size."},
	{Name: "--immutable", Description: "Never modify existing files on the target; abort if a file would be changed."},
	{Name: "--links", Description: "Copy symlinks as .rclonelink files instead of following them (local paths only)."},
	{Name: "--log-level", Value: ValueChoice, Options: []string{"DEBUG", "INFO", "NOTICE", "ERROR"}, Default: "INFO", Description: "How much rclone writes to the output. INFO is used when not set."},
	{Name: "--max-age", Value: ValueDuration, Default: "7d", Description: "Only transfer files younger than this (e.g. 7d, 12h)."},
	{Name: "--max-delete", Value: ValueInt, Default: "100", AllowZero: true, Description: "Abort if more than this number of files would be deleted (0 = never delete). Protects against accidental mass deletion."},
	{Name: "--max-lock", Value: ValueDuration, Default: "2m", Description: "Consider a bisync lock file older than this as stale and ignore it.", Modes: bisyncOnly},
	{Name: "--max-size", Value: ValueSize, Default: "100M", Description: "Only transfer files smaller than this (e.g. 100M, 1.5G)."},
	{Name: "--min-age", Value: ValueDuration, Default: "1h", Description: "Only transfer files older than this (e.g. 1h, 2d)."},
	{Name: "--min-size", Value: ValueSize, Default: "1K", Description: "Only transfer files larger than this (e.g. 1K, 10M)."},
	{Name: "--modify-window", Value: ValueDuration, Default: "2s", Description: "Maximum time difference for modification times to count as equal (e.g. 2s for FAT drives)."},
	{Name: "--multi-thread-streams", Value: ValueInt, Default: "4", Description: "Number of streams used to download a single large file."},
	{Name: "--recover", Description: "Try to recover automatically from an interrupted bisync instead of requiring --resync.", Modes: bisyncOnly},
	{Name: "--resilient", Description: "Allow bisync to retry after recoverable errors instead of requiring --resync.", Modes: bisyncOnly},
	{Name: "--size-only", Description: "Compare files by size only, ignoring modification time."},
	{Name: "--skip-links", Description: "Skip symlinks without warning."},
	{Name: "--suffix", Value: ValueText, Default: ".bak", Description: "Add this suffix to files that would be overwritten or deleted (with --backup-dir, or in place)."},
	{Name: "--track-renames", Description: "Detect renamed or moved files and rename them on the target instead of uploading again.", Modes: syncOnly},
	{Name: "--transfers", Value: ValueInt, Default: "4", Description: "Number of files transferred in parallel."},
	{Name: "--update", Description: "Skip files that are newer on the target."},
}

var (
	sizeRe     = regexp.MustCompile(`(?i)^(\d+(\.\d+)?[KMGTP]?i?B?|off)$`)
	durationRe = regexp.MustCompile(`^((\d+(\.\d+)?(ns|us|ms|s|m|h|d|w|M|y))+|off)$`)
)

// FlagDefFor returns the catalog entry for a stored flag line, or false for unknown/legacy flags.
func FlagDefFor(line string) (FlagDef, bool) {
	name, _ := splitFlagLine(line)
	i := slices.IndexFunc(FlagCatalog, func(d FlagDef) bool { return d.Name == name })
	if i < 0 {
		return FlagDef{}, false
	}
	return FlagCatalog[i], true
}

// FormatFlag validates value against def and returns the stored line ("--transfers 8").
func FormatFlag(def FlagDef, value string) (string, error) {
	value = strings.TrimSpace(value)
	if def.Value == ValueNone {
		if value != "" {
			return "", fmt.Errorf("%s takes no value.", def.Name)
		}
		return def.Name, nil
	}
	if value == "" {
		return "", fmt.Errorf("%s needs a value %s.", def.Name, def.Hint())
	}
	if strings.ContainsAny(value, "\r\n") {
		return "", fmt.Errorf("%s: the value must be a single line.", def.Name)
	}
	if strings.HasPrefix(value, "-") {
		return "", fmt.Errorf("%s: the value must not start with \"-\".", def.Name)
	}
	var ok bool
	switch def.Value {
	case ValueInt:
		n, err := strconv.Atoi(value)
		ok = err == nil && (n > 0 || n == 0 && def.AllowZero)
	case ValueSize:
		ok = sizeRe.MatchString(value)
	case ValueDuration:
		ok = durationRe.MatchString(value)
	case ValueChoice:
		ok = slices.Contains(def.Options, value)
	default:
		ok = true
	}
	if !ok {
		return "", fmt.Errorf("%s: %q is not a valid %s.", def.Name, value, def.Hint())
	}
	return def.Name + " " + value, nil
}

// OnAddFlag validates and returns the stored line; the view adds the badge.
func (p *PairPresenter) OnAddFlag(current []string, mode string, def FlagDef, value string) (string, error) {
	if hasFlag(current, def.Name) {
		return "", fmt.Errorf("%s is already added.", def.Name)
	}
	if !def.AllowedIn(model.Mode(mode)) {
		return "", fmt.Errorf("%s is not available for %s.", def.Name, mode)
	}
	return FormatFlag(def, value)
}

// OnAddPattern validates a new include/exclude pattern; other is the opposite list.
func (p *PairPresenter) OnAddPattern(current, other []string, pattern string) (string, error) {
	pattern = strings.TrimSpace(pattern)
	switch {
	case pattern == "":
		return "", errors.New("Enter a pattern.")
	case strings.ContainsAny(pattern, "\r\n"):
		return "", errors.New("A pattern must be a single line.")
	case slices.Contains(current, pattern):
		return "", fmt.Errorf("%q is already added.", pattern)
	case slices.Contains(other, pattern):
		return "", fmt.Errorf("%q is in both include and exclude.", pattern)
	}
	return pattern, nil
}

// AvailableFlags returns the catalog for the mode without the flags already in current.
func (p *PairPresenter) AvailableFlags(mode string, current []string) []FlagDef {
	var defs []FlagDef
	for _, d := range FlagCatalog {
		if d.AllowedIn(model.Mode(mode)) && !hasFlag(current, d.Name) {
			defs = append(defs, d)
		}
	}
	return defs
}

// validateFlags checks the flags on save; unknown legacy flags pass unless clonecmdr sets them itself.
func validateFlags(lines []string, mode model.Mode) error {
	for _, line := range lines {
		name, value := splitFlagLine(line)
		if name == "--dry-run" || name == "-n" || name == "--resync" {
			return fmt.Errorf("%s is set by clonecmdr, remove it from the flags.", name)
		}
		def, ok := FlagDefFor(line)
		if !ok {
			continue
		}
		if !def.AllowedIn(mode) {
			return fmt.Errorf("%q is not available for %s, remove it.", name, mode)
		}
		if _, err := FormatFlag(def, value); err != nil {
			return err
		}
	}
	return nil
}

func hasFlag(lines []string, name string) bool {
	return slices.ContainsFunc(lines, func(l string) bool {
		n, _ := splitFlagLine(l)
		return n == name
	})
}

// splitFlagLine splits "--name value" or "--name=value" into name and value.
func splitFlagLine(line string) (name, value string) {
	line = strings.TrimSpace(line)
	if i := strings.IndexAny(line, " \t="); i >= 0 {
		return line[:i], strings.TrimSpace(line[i+1:])
	}
	return line, ""
}
