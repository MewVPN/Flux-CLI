package agent

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const repo = "MewVPN/Flux"

type githubRelease struct {
	TagName string `json:"tag_name"`
}

func ResolveBinaryURL(version, remoteArch string) (string, error) {

	arch := normalizeArch(remoteArch)

	if version == "" || version == "latest" {
		var err error
		version, err = fetchLatestVersion()
		if err != nil {
			return "", fmt.Errorf("failed to fetch latest version: %w", err)
		}
	}

	filename, err := resolveFilename(arch)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"https://github.com/%s/releases/download/%s/%s",
		repo,
		version,
		filename,
	), nil
}

func fetchLatestVersion() (string, error) {

	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return "", fmt.Errorf("github api returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var release githubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return "", err
	}

	if release.TagName == "" {
		return "", fmt.Errorf("invalid latest release response")
	}

	return release.TagName, nil
}

func resolveFilename(arch string) (string, error) {

	switch arch {
	case "amd64":
		return "flux-linux-amd64", nil
	case "arm64":
		return "flux-linux-arm64", nil
	case "arm":
		return "flux-linux-arm", nil
	default:
		return "", fmt.Errorf("unsupported architecture: %s", arch)
	}
}

func normalizeArch(raw string) string {

	raw = strings.TrimSpace(raw)

	switch raw {
	case "x86_64":
		return "amd64"
	case "aarch64":
		return "arm64"
	case "armv7l", "armv6l":
		return "arm"
	default:
		return raw
	}
}
