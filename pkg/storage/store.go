package storage

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

type ContainerStore struct {
	baseDir string
}

type ContainerRecord struct {
	id             string
	pid            int32
	name           string
	createdAt      int64
	startedAt      int64
	finishedAt     int64
	containerState string
	bundlePath     string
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
	config := make(map[string]any)

	config["ID"] = record.id
	config["PID"] = record.pid
	config["Name"] = record.name
	config["Created At"] = time.Unix(record.createdAt, 0).UTC()
	config["Started At"] = time.Unix(record.startedAt, 0).UTC()
	config["Finished At"] = time.Unix(record.finishedAt, 0).UTC()
	config["State"] = record.containerState
	config["Bundle Path"] = record.bundlePath

	// Build the target file path
	dirPath := filepath.Join(s.baseDir, record.id)
	filePath := filepath.Join(dirPath, "state.json")

	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return errors.New("Problem in creating directory")
	}

	// Convert map to formatted JSON bytes
	jsonBytes, err := json.MarshalIndent(config, "", "  ")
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
