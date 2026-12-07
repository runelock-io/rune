package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

const githubReleasesURL = "https://api.github.com/repos/runelock-io/rune/releases/latest"

type ghRelease struct {
	TagName string    `json:"tag_name"`
	Assets  []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update the Rune CLI to the latest release",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Current version: %s\n", c(accent, Version))
		fmt.Print("Checking for updates... ")

		release, err := fetchLatestRelease()
		if err != nil {
			fmt.Println()
			Error("Failed to check for updates: " + err.Error())
			return
		}

		fmt.Println(c(ok, "done"))

		if release.TagName == Version {
			Success("Already up to date (" + Version + ")")
			return
		}

		fmt.Printf("New version available: %s\n", c(accent, release.TagName))

		assetName := assetNameForPlatform()
		url := findAssetURL(release.Assets, assetName)
		if url == "" {
			Error(fmt.Sprintf("No binary found for your platform (%s/%s)", runtime.GOOS, runtime.GOARCH))
			return
		}

		execPath, err := os.Executable()
		if err != nil {
			Error("Could not determine executable path: " + err.Error())
			return
		}

		fmt.Printf("Downloading %s... ", c(accent, assetName))
		if err := downloadAndReplace(url, execPath); err != nil {
			fmt.Println()
			Error("Update failed: " + err.Error())
			return
		}
		fmt.Println(c(ok, "done"))

		Success(fmt.Sprintf("Updated to %s — restart your shell if needed", release.TagName))
	},
}

func fetchLatestRelease() (*ghRelease, error) {
	req, err := http.NewRequest("GET", githubReleasesURL, nil)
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

func assetNameForPlatform() string {
	name := fmt.Sprintf("rune_%s_%s", runtime.GOOS, runtime.GOARCH)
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

	// Create temp file in the same directory as the destination so os.Rename
	// stays on the same filesystem device (avoids cross-device link errors).
	dir := filepath.Dir(destPath)
	tmp, err := os.CreateTemp(dir, ".rune-update-*")
	if err != nil {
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

	// Unlink the existing binary before replacing it. On macOS the kernel sends
	// SIGKILL if a process renames directly over its own mapped executable inode.
	// Removing the directory entry first keeps the old inode alive in memory for
	// the running process while freeing the path for the new binary.
	if err := os.Remove(destPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("cannot remove old binary: %w\n  hint: try running with sudo", err)
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		return fmt.Errorf("cannot place new binary: %w\n  hint: try running with sudo", err)
	}

	return nil
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
