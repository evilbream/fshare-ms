package utils

import "testing"

func TestCreateUniqueFnDefault(t *testing.T) {
	original := "file.txt"
	expected := "file(1).txt"

	unique, err := CreateUniqueFilename(original)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if unique != expected {
		t.Errorf("Expected %s, got %s", expected, unique)
	}
}
