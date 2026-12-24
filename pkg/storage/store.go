package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type ContainerStore struct {
	baseDir string
}

func (s *ContainerStore) AssembleBundle(id string, rootfsPath string, args []string, readonly bool) (_ string, err error) {
	if !filepath.IsLocal(id) || id == "." || filepath.Base(id) != id {
		return "", fmt.Errorf("invalid container ID %q", id)
	}
	if len(args) == 0 || args[0] == "" {
		return "", errors.New("container command must include an executable")
	}

	rootfsInfo, err := os.Stat(rootfsPath)
	if err != nil {
		return "", fmt.Errorf("inspect rootfs %q: %w", rootfsPath, err)
	}
	if !rootfsInfo.IsDir() {
		return "", fmt.Errorf("rootfs %q is not a directory", rootfsPath)
	}

	containerPath := filepath.Join(s.baseDir, id)
	if err := os.MkdirAll(containerPath, 0755); err != nil {
		return "", fmt.Errorf("create container directory %q: %w", containerPath, err)
	}
	bundlePath := filepath.Join(containerPath, "bundle")
	if err := os.Mkdir(bundlePath, 0755); err != nil {
		return "", fmt.Errorf("create bundle directory %q: %w", bundlePath, err)
	}

	// This call owns the bundle directory only after Mkdir succeeds.
	defer func() {
		if err != nil {
			if cleanupErr := os.RemoveAll(bundlePath); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("remove incomplete bundle %q: %w", bundlePath, cleanupErr))
			}
		}
	}()

	// Archive mode preserves permissions and links within the rootfs.
	rootfsContents := rootfsPath + string(filepath.Separator) + "."
	rootfsCopyPath := filepath.Join(bundlePath, "rootfs")
	copyRootfs := exec.Command("cp", "-a", "--", rootfsContents, rootfsCopyPath)
	if output, err := copyRootfs.CombinedOutput(); err != nil {
		return "", fmt.Errorf("copy rootfs %q: %w: %s", rootfsPath, err, strings.TrimSpace(string(output)))
	}

	spec := exec.Command("runc", "spec")
	spec.Dir = bundlePath
	if output, err := spec.CombinedOutput(); err != nil {
		return "", fmt.Errorf("generate OCI config in %q: %w: %s", bundlePath, err, strings.TrimSpace(string(output)))
	}

	configPath := filepath.Join(bundlePath, "config.json")
	rawBytes, err := os.ReadFile(configPath)
	if err != nil {
		return "", fmt.Errorf("read OCI config: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(rawBytes))
	decoder.UseNumber()
	var config map[string]any
	if err := decoder.Decode(&config); err != nil {
		return "", fmt.Errorf("decode OCI config: %w", err)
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

	updated, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode OCI config: %w", err)
	}
	if err := os.WriteFile(configPath, updated, 0644); err != nil {
		return "", fmt.Errorf("write OCI config: %w", err)
	}

	return bundlePath, nil
}
