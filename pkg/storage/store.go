package storage

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

type ContainerStore struct {
	baseDir string
}

func (s *ContainerStore) AssembleBundle(id string, rootfsPath string, args []string, readonly bool) (string, error) {
	// Create a directory at the bundle path
	bundlePath := filepath.Join(s.baseDir, id, "bundle")
	if err := os.MkdirAll(bundlePath, 0755); err != nil {
		return "", err
	}

	// Check validity of rootfs path and copy it over to bundlepath
	rootfsInfo, err := os.Stat(rootfsPath)
	rootfsCopyPath := filepath.Join(bundlePath, "rootfs")
	if err != nil {
		return "", err
	}
	if !rootfsInfo.IsDir() {
		return "", errors.New("rootfs path is not a directory")
	}
	if err := os.CopyFS(rootfsCopyPath, os.DirFS(rootfsPath)); err != nil {
		return "", err
	}

	// Create default config.json at bundlepath
	cmd := exec.Command("runc", "spec")
	cmd.Dir = bundlePath
	if err := cmd.Run(); err != nil {
		return "", err
	}

	// Edit the config.json
	configPath := filepath.Join(bundlePath, "config.json")
	var config map[string]any
	rawBytes, err := os.ReadFile(configPath)
	if err != nil {
		return "", err
	}
	if err := json.Unmarshal(rawBytes, &config); err != nil {
		return "", err
	}

	root, rootOK := config["root"].(map[string]any)
	process, processOK := config["process"].(map[string]any)
	if !rootOK || !processOK {
		return "", errors.New("OCI config is missing a valid root or process object")
	}
	root["path"] = "rootfs"
	root["readonly"] = readonly
	process["args"] = args
	process["terminal"] = false

	// Write back to the config.json
	updated, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(configPath, updated, 0644); err != nil {
		return "", err
	}

	return bundlePath, nil
}
