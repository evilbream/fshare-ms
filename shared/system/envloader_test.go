package system

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindFileInProjectRoot(t *testing.T) {
	// Create a temporary directory structure for testing
	tempDir := t.TempDir()
	subDir := filepath.Join(tempDir, "subdir")
	if err := os.Mkdir(subDir, 0755); err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}

	// Create a test file in the temp directory
	testFile := filepath.Join(tempDir, "test.env")
	if _, err := os.Create(testFile); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Change working directory to the subdir
	if err := os.Chdir(subDir); err != nil {
		t.Fatalf("Failed to change directory: %v", err)
	}

	// Test finding the file in the project root
	foundDir, err := findFileInProjectRoot("test.env")
	if err != nil {
		t.Fatalf("Expected to find test.env, but got error: %v", err)
	}
	if foundDir != tempDir {
		t.Fatalf("Expected to find test.env in %s, but found in %s", tempDir, foundDir)
	}

	// create file in subdir and test that it is found
	subTestFile := filepath.Join(subDir, "subtest.env")
	if _, err := os.Create(subTestFile); err != nil {
		t.Fatalf("Failed to create sub test file: %v", err)
	}

	foundDir, err = findFileInProjectRoot("subtest.env")
	if err != nil {
		t.Fatalf("Expected to find subtest.env, but got error: %v", err)
	}
	if foundDir != subDir {
		t.Fatalf("Expected to find subtest.env in %s, but found in %s", subDir, foundDir)
	}
}

func TestLoadEnv(t *testing.T) {
	// Create a temporary .env file for testing
	tempDir := t.TempDir()
	envFile := filepath.Join(tempDir, ".env")
	content := "TEST_KEY=TEST_VALUE\n# This is a comment\nINVALID_LINE\n"
	if err := os.WriteFile(envFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create .env file: %v", err)
	}

	// Load the environment variables from the .env file
	if err := LoadEnv(envFile); err != nil {
		t.Fatalf("Failed to load .env file: %v", err)
	}

	// Check if the environment variable was set correctly
	value := os.Getenv("TEST_KEY")
	if value != "TEST_VALUE" {
		t.Fatalf("Expected TEST_KEY to be 'TEST_VALUE', but got '%s'", value)
	}
}
