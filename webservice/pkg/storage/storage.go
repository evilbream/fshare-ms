package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type FileStorage[T any] struct {
	mu       sync.RWMutex
	items    map[uint64]T
	fPath    string
	isLoaded bool
	nextID   uint64
}

func NewFileStorage[T any](fPath string) (*FileStorage[T], error) {
	info, err := os.Stat(fPath)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to access storage file: %w", err)
	}

	storage := &FileStorage[T]{
		fPath:  fPath,
		items:  make(map[uint64]T),
		nextID: 1,
	}

	// create file if it does not exist
	if os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(fPath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create storage directory: %w", err)
		}
		file, err := os.Create(fPath)
		if err != nil {
			return nil, fmt.Errorf("failed to create storage file: %w", err)
		}
		file.Close()
		return storage, nil
	}

	if info.IsDir() {
		return nil, fmt.Errorf("storage path exists but is a directory: %s", fPath)
	}
	if err := storage.loadFromFile(); err != nil {
		return nil, fmt.Errorf("failed to load storage file: %w", err)
	}
	storage.recomputeNextID()
	return storage, nil
}

func (fs *FileStorage[T]) recomputeNextID() {
	var max uint64
	for id := range fs.items {
		if id > max {
			max = id
		}
	}
	fs.nextID = max + 1
}

func (fs *FileStorage[T]) loadFromFile() error {
	if fs.isLoaded {
		return nil
	}
	filedata, err := os.ReadFile(fs.fPath)
	if err != nil {
		return fmt.Errorf("failed to read storage file: %w", err)
	}

	if len(filedata) > 0 {
		if err := json.Unmarshal(filedata, &fs.items); err != nil {
			return fmt.Errorf("failed to load data from storage file: %w", err)
		}
	}
	fs.isLoaded = true
	return nil
}

func (fs *FileStorage[T]) persist() error {
	data, err := json.MarshalIndent(fs.items, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	tmp := fs.fPath + ".tmp"

	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("failed to write to storage file: %w", err)
	}

	if err := os.Rename(tmp, fs.fPath); err != nil {
		return fmt.Errorf("failed to rename temp storage file: %w", err)
	}

	return nil
}

func (fs *FileStorage[T]) Save(item T) (uint64, error) {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	id := fs.nextID
	fs.nextID++
	fs.items[id] = item
	if err := fs.persist(); err != nil {
		return 0, fmt.Errorf("failed to persist data: %w", err)
	}

	return fs.nextID, nil
}

func (fs *FileStorage[T]) Update(item T, id uint64) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	item, exists := fs.items[id]
	if !exists {
		return fmt.Errorf("item with id %d does not exist", id)
	}

	fs.items[id] = item
	if err := fs.persist(); err != nil {
		return fmt.Errorf("failed to persist data: %w", err)
	}

	return nil
}

func (fs *FileStorage[T]) Get(id uint64) (T, bool) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	item, exists := fs.items[id]
	return item, exists
}

func (fs *FileStorage[T]) List() []T {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	items := make([]T, 0, len(fs.items))
	for _, item := range fs.items {
		items = append(items, item)
	}
	return items
}

func (fs *FileStorage[T]) Delete(id uint64) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	delete(fs.items, id)
	if err := fs.persist(); err != nil {
		return fmt.Errorf("failed to persist data: %w", err)
	}
	return nil
}
