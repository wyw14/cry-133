package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/wyw14/cry-133/internal/model"
)

type Appender interface {
	Append(model.Event) (model.Event, error)
}

type Reader interface {
	ReadAll() ([]model.Event, error)
}

type Store struct {
	mu   sync.Mutex
	path string
	next uint64
}

func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("journal path is required")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create journal directory: %w", err)
	}
	store := &Store{path: path, next: 1}
	events, err := store.ReadAll()
	if err != nil {
		return nil, err
	}
	for _, event := range events {
		if event.Sequence >= store.next {
			store.next = event.Sequence + 1
		}
	}
	return store, nil
}

func (store *Store) Path() string {
	return store.path
}

func (store *Store) Append(event model.Event) (model.Event, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := event.Validate(); err != nil {
		return model.Event{}, err
	}
	event.Sequence = store.next
	encoded, err := json.Marshal(event)
	if err != nil {
		return model.Event{}, err
	}
	file, err := os.OpenFile(store.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return model.Event{}, fmt.Errorf("open journal: %w", err)
	}
	if _, err = file.Write(append(encoded, '\n')); err != nil {
		file.Close()
		return model.Event{}, fmt.Errorf("append journal: %w", err)
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return model.Event{}, fmt.Errorf("sync journal: %w", err)
	}
	if err = file.Close(); err != nil {
		return model.Event{}, fmt.Errorf("close journal: %w", err)
	}
	store.next++
	return event, nil
}

func (store *Store) ReadAll() ([]model.Event, error) {
	file, err := os.Open(store.path)
	if errors.Is(err, os.ErrNotExist) {
		return []model.Event{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open journal for read: %w", err)
	}
	defer file.Close()
	var events []model.Event
	scanner := bufio.NewScanner(file)
	buffer := make([]byte, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	for scanner.Scan() {
		var event model.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, fmt.Errorf("decode journal line %d: %w", len(events)+1, err)
		}
		if err := event.Validate(); err != nil {
			return nil, fmt.Errorf("validate journal line %d: %w", len(events)+1, err)
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan journal: %w", err)
	}
	return events, nil
}
