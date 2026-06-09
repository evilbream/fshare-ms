package storage

import (
	"slices"
	"testing"
)

func TestStorage(t *testing.T) {
	tempFile := t.TempDir() + "/storage.json"
	fileStorage, err := NewFileStorage[string](tempFile)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}
	nextID, err := fileStorage.Save("test1")
	if err != nil || nextID != 2 {
		t.Fatalf("Failed to save item: %v", err)
	}

	item, exists := fileStorage.Get(1)
	if !exists {
		t.Fatal("Expected item with ID 1 to exist, but it does not")
	}

	if item != "test1" {
		t.Fatalf("Expected 'test1', got '%s'", item)
	}

	notPresent, exists := fileStorage.Get(2)
	if exists {
		t.Fatalf("Expected item with ID 2 to not exist, but it does with value '%s'", notPresent)
	}

	nextID, err = fileStorage.Save("er")
	if err != nil || nextID != 3 {
		t.Fatalf("Failed to save second item: %v", err)
	}

	listedItems := fileStorage.List()
	if len(listedItems) != 2 {
		t.Fatalf("Expected 2 items in storage, got %d", len(listedItems))
	}

	if !slices.Contains(listedItems, "test1") || !slices.Contains(listedItems, "er") {
		t.Fatalf("Expected items 'test1' and 'er', got '%s' and '%s'", listedItems[0], listedItems[1])
	}

	if err := fileStorage.Delete(1); err != nil {
		t.Fatalf("Failed to delete item: %v", err)
	}
}
