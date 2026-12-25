package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

type ContainerStore struct {
	baseDir string
}

type ContainerRecord struct {
	ID         string `json:"id"`
	PID        int32  `json:"pid"`
	Name       string `json:"name"`
	CreatedAt  int64  `json:"created_at"`
	StartedAt  int64  `json:"started_at"`
	FinishedAt int64  `json:"finished_at"`
	State      string `json:"state"`
	BundlePath string `json:"bundle_path"`
}

func atomicWriteFile(statePath string, data []byte) error {
	// Create a temp file in the same directory
	tmp, err := os.CreateTemp(filepath.Dir(statePath), ".state-*.tmp")
	if err != nil {
		return err
	}

	// remove the temporary file when the function exits
	// defer schedules code to run right before function exits regardless of which return line gets hit
	defer os.Remove(tmp.Name())
	closed := false
	defer func() {
		if !closed {
			_ = tmp.Close()
		}
	}()

	// Write data into the temp file
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}

	// Close file
	closed = true
	if err := tmp.Close(); err != nil {
		return err
	}

	// Rename the temp file
	return os.Rename(tmp.Name(), statePath)
}

func (s *ContainerStore) Save(record ContainerRecord) error {
	// Build the target file path
	dirPath := filepath.Join(s.baseDir, record.ID)
	filePath := filepath.Join(dirPath, "state.json")

	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return errors.New("Problem in creating directory")
	}

	// Convert the record to formatted JSON bytes
	jsonBytes, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return errors.New("Error in creating JSON")
	}

	// Atomic write it onto a file
	if err := atomicWriteFile(filePath, jsonBytes); err != nil {
		return errors.New("Failed to do atomic write")
	}
	return nil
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

func (s *ContainerStore) LoadAll() ([]ContainerRecord, error) {
	// A fresh store may not have a directory yet.
	entries, err := os.ReadDir(s.baseDir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read container directory %q: %w", s.baseDir, err)
	}

	var records []ContainerRecord
	var loadErrors []error
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		// A container directory may exist before its first save.
		statePath := filepath.Join(s.baseDir, entry.Name(), "state.json")
		data, err := os.ReadFile(statePath)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			loadErrors = append(loadErrors, fmt.Errorf("read %q: %w", statePath, err))
			continue
		}

		var record ContainerRecord
		if err := json.Unmarshal(data, &record); err != nil {
			loadErrors = append(loadErrors, fmt.Errorf("decode %q: %w", statePath, err))
			continue
		}
		if record.ID != entry.Name() {
			loadErrors = append(loadErrors, fmt.Errorf("container ID %q in %q does not match directory %q", record.ID, statePath, entry.Name()))
			continue
		}

		records = append(records, record)
	}

	return records, errors.Join(loadErrors...)
}

func (s *ContainerStore) Delete(id string) error {
	// Only remove a single container directory under baseDir.
	if !filepath.IsLocal(id) || id == "." || filepath.Base(id) != id {
		return fmt.Errorf("invalid container ID %q", id)
	}

	containerPath := filepath.Join(s.baseDir, id)
	if err := os.RemoveAll(containerPath); err != nil {
		return fmt.Errorf("remove container directory %q: %w", containerPath, err)
	}
	return nil
}
