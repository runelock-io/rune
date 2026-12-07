package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	sreset  = "\033[0m"
	sdim    = "\033[2m"
	sbold   = "\033[1m"
	saccent = "\033[38;5;110m"
	sok     = "\033[38;5;108m"
	serr    = "\033[38;5;203m"
)

func sColorEnabled() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func sc(code, s string) string {
	if !sColorEnabled() {
		return s
	}
	return code + s + sreset
}

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func fetchLatestRelease() (*ghRelease, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/repos/runelock-io/rune/releases/latest", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API returned %d", resp.StatusCode)
	}

	var release ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return nil, err
	}
	return &release, nil
}

func serverAssetName() string {
	name := fmt.Sprintf("rune-server_%s_%s", runtime.GOOS, runtime.GOARCH)
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return name
}

func findAssetURL(assets []ghAsset, name string) string {
	for _, a := range assets {
		if strings.EqualFold(a.Name, name) {
			return a.BrowserDownloadURL
		}
	}
	return ""
}

func downloadAndReplace(url, destPath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned %d", resp.StatusCode)
	}

	// Create the temp file in the same directory as the destination.
	// os.Rename across different filesystems (e.g. /tmp → /usr/local/bin) is
	// not atomic and fails on some systems, so we stay on the same device.
	dir := filepath.Dir(destPath)
	tmp, err := os.CreateTemp(dir, ".rune-server-update-*")
	if err != nil {
		// If we can't write to the bin dir the user likely needs sudo.
		return fmt.Errorf("%w\n  hint: try running with sudo", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := io.Copy(tmp, resp.Body); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()

	if err := os.Chmod(tmpPath, 0755); err != nil {
		return err
	}

	// On macOS the kernel sends SIGKILL if a process renames directly over its
	// own mapped executable inode. Unlinking first frees the directory entry
	// while the running process keeps the original inode alive in memory.
	if err := os.Remove(destPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("cannot remove old binary: %w\n  hint: try running with sudo", err)
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("cannot place new binary: %w\n  hint: try running with sudo", err)
	}

	return nil
}

// SelfUpdate checks GitHub for a newer rune-server release and replaces the
// running binary in-place. The server must be restarted for the new version to take effect.
func SelfUpdate() {
	sep := "  " + strings.Repeat("─", 52)

	fmt.Println()
	fmt.Println(sep)
	fmt.Printf("  %s%srune-server update%s\n", sbold, saccent, sreset)
	fmt.Println(sep)
	fmt.Println()

	fmt.Printf("  Current version: %s\n", sc(saccent, Version))
	fmt.Print("  Checking for updates... ")

	release, err := fetchLatestRelease()
	if err != nil {
		fmt.Println()
		fmt.Fprintf(os.Stderr, "\n  %s✗%s  Failed to check for updates: %s\n\n", serr, sreset, err)
		os.Exit(1)
	}
	fmt.Println(sc(sok, "done"))

	if release.TagName == Version {
		fmt.Printf("\n  %s✔%s  Already up to date (%s)\n\n", sok, sreset, Version)
		return
	}

	fmt.Printf("  New version available: %s\n", sc(saccent, release.TagName))

	assetName := serverAssetName()
	url := findAssetURL(release.Assets, assetName)
	if url == "" {
		fmt.Fprintf(os.Stderr, "\n  %s✗%s  No binary found for your platform (%s/%s)\n\n",
			serr, sreset, runtime.GOOS, runtime.GOARCH)
		os.Exit(1)
	}

	execPath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "\n  %s✗%s  Could not determine executable path: %s\n\n", serr, sreset, err)
		os.Exit(1)
	}

	fmt.Printf("  Downloading %s... ", sc(saccent, assetName))
	if err := downloadAndReplace(url, execPath); err != nil {
		fmt.Println()
		fmt.Fprintf(os.Stderr, "\n  %s✗%s  Update failed: %s\n\n", serr, sreset, err)
		os.Exit(1)
	}
	fmt.Println(sc(sok, "done"))

	fmt.Println()
	fmt.Println(sep)
	fmt.Printf("  %s✔  Updated to %s%s\n", sok, release.TagName, sreset)
	fmt.Printf("  %sRestart rune-server for the new version to take effect.%s\n", sdim, sreset)
	fmt.Println(sep)
	fmt.Println()
}

// PrintVersion prints the current server version.
func PrintVersion() {
	fmt.Printf("rune-server %s\n", Version)
}
