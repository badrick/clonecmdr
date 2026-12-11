package model

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	updateRepo       = "badrick/clonecmdr"
	latestReleaseURL = "https://api.github.com/repos/" + updateRepo + "/releases/latest"
)

// Release is the latest published GitHub release.
type Release struct {
	Version  string // without leading "v"
	Notes    string // Markdown, leading "# [x.y.z](...)" heading stripped
	AssetURL string // "" when the release has no asset for this platform
	SHA256   string // hex from the asset digest; "" when GitHub reported none
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	Body    string `json:"body"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Digest             string `json:"digest"`
	} `json:"assets"`
}

// LatestRelease fetches the latest GitHub release.
func LatestRelease(ctx context.Context) (Release, error) {
	response, err := httpGet(ctx, latestReleaseURL, "application/vnd.github+json")
	if err != nil {
		return Release{}, fmt.Errorf("fetch latest release: %w", err)
	}
	defer response.Body.Close()
	var latest githubRelease
	if err := json.NewDecoder(response.Body).Decode(&latest); err != nil {
		return Release{}, fmt.Errorf("parse latest release: %w", err)
	}

	release := Release{Version: strings.TrimPrefix(latest.TagName, "v"), Notes: releaseNotes(latest.Body)}
	name := assetName()
	for _, asset := range latest.Assets {
		if name == "" || asset.Name != name {
			continue
		}
		release.AssetURL = asset.BrowserDownloadURL
		if hash, ok := strings.CutPrefix(asset.Digest, "sha256:"); ok {
			release.SHA256 = hash
		}
		break
	}
	return release, nil
}

// NewerVersion reports whether latest is a higher major.minor.patch than current; unparsable => false.
func NewerVersion(current, latest string) bool {
	currentParts, ok := parseVersion(current)
	if !ok {
		return false
	}
	latestParts, ok := parseVersion(latest)
	if !ok {
		return false
	}
	for i := range currentParts {
		if latestParts[i] != currentParts[i] {
			return latestParts[i] > currentParts[i]
		}
	}
	return false
}

// InstallUpdate downloads the release asset and replaces the running executable with it.
// The old executable is kept as <exe>.old since Windows cannot delete a running executable.
func InstallUpdate(ctx context.Context, release Release) error {
	if err := requireHTTPS(release.AssetURL); err != nil {
		return err
	}
	executable, err := executablePath()
	if err != nil {
		return err
	}
	newPath := executable + ".new"
	if err := download(ctx, release.AssetURL, release.SHA256, newPath); err != nil {
		os.Remove(newPath)
		return err
	}

	oldPath := executable + ".old"
	os.Remove(oldPath)
	if err := os.Rename(executable, oldPath); err != nil {
		os.Remove(newPath)
		return fmt.Errorf("move current executable: %w", err)
	}
	if err := os.Rename(newPath, executable); err != nil {
		os.Rename(oldPath, executable)
		os.Remove(newPath)
		return fmt.Errorf("move new executable: %w", err)
	}
	return nil
}

// StartExecutable starts the executable with the current arguments; the caller quits afterwards.
func StartExecutable() error {
	executable, err := executablePath()
	if err != nil {
		return err
	}
	if err := exec.Command(executable, os.Args[1:]...).Start(); err != nil {
		return fmt.Errorf("start new executable: %w", err)
	}
	return nil
}

// RemoveOldExecutable deletes the <exe>.old left by a previous update.
func RemoveOldExecutable() error {
	executable, err := executablePath()
	if err != nil {
		return err
	}
	if err := os.Remove(executable + ".old"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove old executable: %w", err)
	}
	return nil
}

// download writes assetURL to path and verifies its sha256 when wantSHA256 is set.
func download(ctx context.Context, assetURL, wantSHA256, path string) error {
	response, err := httpGet(ctx, assetURL, "application/octet-stream")
	if err != nil {
		return fmt.Errorf("download release: %w", err)
	}
	defer response.Body.Close()

	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return fmt.Errorf("create new executable: %w", err)
	}
	hash := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, hash), response.Body); err != nil {
		file.Close()
		return fmt.Errorf("write new executable: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("write new executable: %w", err)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); wantSHA256 != "" && !strings.EqualFold(got, wantSHA256) {
		return fmt.Errorf("download release: sha256 mismatch (got %s, want %s)", got, wantSHA256)
	}
	return nil
}

// httpGet requests rawURL and fails unless the response is 200 OK.
func httpGet(ctx context.Context, rawURL, accept string) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Accept", accept)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, errors.New(response.Status)
	}
	return response, nil
}

// releaseNotes drops the leading "# [x.y.z](...)" heading semantic-release puts first.
func releaseNotes(body string) string {
	body = strings.TrimSpace(body)
	if strings.HasPrefix(body, "#") {
		_, rest, _ := strings.Cut(body, "\n")
		body = strings.TrimSpace(rest)
	}
	return body
}

// requireHTTPS rejects URLs that would download code over an unauthenticated connection.
func requireHTTPS(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("parse url: %w", err)
	}
	if parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("parse url: %q is not an https url", rawURL)
	}
	return nil
}

// assetName is the release asset for this platform (see .releaserc.json); "" when none is published.
func assetName() string {
	switch runtime.GOOS {
	case "windows":
		return "clonecmdr.exe"
	case "linux":
		return "clonecmdr"
	}
	return ""
}

func executablePath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate executable: %w", err)
	}
	executable, err = filepath.EvalSymlinks(executable)
	if err != nil {
		return "", fmt.Errorf("locate executable: %w", err)
	}
	return executable, nil
}

// parseVersion splits a major.minor.patch version, ignoring a leading "v".
func parseVersion(version string) ([3]int, bool) {
	var parts [3]int
	fields := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(fields) != len(parts) {
		return parts, false
	}
	for i, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return parts, false
		}
		parts[i] = n
	}
	return parts, true
}
