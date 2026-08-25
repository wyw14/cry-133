package journal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type SnapshotStore struct {
	mu   sync.RWMutex
	root string
}

func NewSnapshotStore(root string) (*SnapshotStore, error) {
	if root == "" {
		return nil, errors.New("snapshot root is required")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, fmt.Errorf("create snapshot root: %w", err)
	}
	return &SnapshotStore{root: root}, nil
}

func (store *SnapshotStore) path(name string) (string, error) {
	if name == "" || filepath.Base(name) != name {
		return "", errors.New("snapshot name must be a file name")
	}
	return filepath.Join(store.root, name+".json"), nil
}

func (store *SnapshotStore) Save(name string, value any) error {
	path, err := store.path(name)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode snapshot: %w", err)
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	temporary, err := os.CreateTemp(store.root, name+"-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary snapshot: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err = temporary.Write(encoded); err != nil {
		temporary.Close()
		return fmt.Errorf("write temporary snapshot: %w", err)
	}
	if err = temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("sync temporary snapshot: %w", err)
	}
	if err = temporary.Close(); err != nil {
		return fmt.Errorf("close temporary snapshot: %w", err)
	}
	if err = os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("replace snapshot: %w", err)
	}
	return nil
}

func (store *SnapshotStore) Load(name string, target any) error {
	path, err := store.path(name)
	if err != nil {
		return err
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	encoded, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read snapshot: %w", err)
	}
	if err := json.Unmarshal(encoded, target); err != nil {
		return fmt.Errorf("decode snapshot: %w", err)
	}
	return nil
}

func (store *SnapshotStore) Exists(name string) bool {
	path, err := store.path(name)
	if err != nil {
		return false
	}
	store.mu.RLock()
	defer store.mu.RUnlock()
	_, err = os.Stat(path)
	return err == nil
}
