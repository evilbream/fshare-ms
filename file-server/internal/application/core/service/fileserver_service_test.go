package service

import (
	"fileserver/internal/application/core/domain"
	"os"
	"path/filepath"
	"testing"
)

const (
	testFileCreateError = "Failed to create test file: %v"
	unexpectedErrorMsg  = "Unexpected error: %v"
)

// Helper function to create test files
func createTestFile(t *testing.T, dir, name string, content []byte) string {
	path := filepath.Join(dir, name)
	err := os.WriteFile(path, content, 0644)
	if err != nil {
		t.Fatalf(testFileCreateError, err)
	}
	return path
}

// Helper function to verify chunks
func verifyChunks(t *testing.T, chunks []domain.GetFileResponse, expectedSize int64, expectedChunks int) {
	if len(chunks) != expectedChunks {
		t.Errorf("Expected %d chunks, got %d", expectedChunks, len(chunks))
	}

	if len(chunks) > 0 {
		// Check total size consistency
		for _, chunk := range chunks {
			if chunk.TotalSize != expectedSize {
				t.Errorf("Expected total size %d, got %d", expectedSize, chunk.TotalSize)
			}
		}

		// Check last chunk marking
		if !chunks[len(chunks)-1].IsLastChunk {
			t.Error("Last chunk should be marked as IsLastChunk=true")
		}

		// Check only last chunk is marked as last
		for i, chunk := range chunks[:len(chunks)-1] {
			if chunk.IsLastChunk {
				t.Errorf("Chunk %d should not be marked as IsLastChunk=true", i)
			}
		}
	}
}

func TestGetFileStreamBasic(t *testing.T) {
	tempDir := t.TempDir()
	fs := NewFileService(DefaultMaxChunkSize, DefaultMinChunkSize)

	t.Run("small file single chunk", func(t *testing.T) {
		content := []byte("Hello, World!")
		filePath := createTestFile(t, tempDir, "small.txt", content)

		request := domain.GetFileRequest{
			Path:      filePath,
			ChunkSize: 1024,
		}

		var chunks []domain.GetFileResponse
		for response := range fs.GetFileStream(request) {
			if response.Error != nil {
				t.Fatalf(unexpectedErrorMsg, response.Error)
			}
			chunks = append(chunks, response)
		}

		verifyChunks(t, chunks, 13, 1)
	})

	t.Run("empty file", func(t *testing.T) {
		filePath := createTestFile(t, tempDir, "empty.txt", []byte{})

		request := domain.GetFileRequest{
			Path:      filePath,
			ChunkSize: 1024,
		}

		var chunks []domain.GetFileResponse
		for response := range fs.GetFileStream(request) {
			if response.Error != nil {
				t.Fatalf(unexpectedErrorMsg, response.Error)
			}
			chunks = append(chunks, response)
		}

		verifyChunks(t, chunks, 0, 0)
	})

	t.Run("file does not exist", func(t *testing.T) {
		request := domain.GetFileRequest{
			Path:      filepath.Join(tempDir, "nonexistent.txt"),
			ChunkSize: 1024,
		}

		hasError := false
		for response := range fs.GetFileStream(request) {
			if response.Error != nil {
				hasError = true
				break
			}
		}

		if !hasError {
			t.Error("Expected error for non-existent file")
		}
	})
}

func TestGetFileStreamMultipleChunks(t *testing.T) {
	tempDir := t.TempDir()
	fs := NewFileService(DefaultMaxChunkSize, DefaultMinChunkSize)

	// Create 5KB test file
	content := make([]byte, 5000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	filePath := createTestFile(t, tempDir, "large.bin", content)

	request := domain.GetFileRequest{
		Path:      filePath,
		ChunkSize: 1024, // 1KB chunks
	}

	var chunks []domain.GetFileResponse
	var totalReceived int64

	for response := range fs.GetFileStream(request) {
		if response.Error != nil {
			t.Fatalf(unexpectedErrorMsg, response.Error)
		}
		chunks = append(chunks, response)
		totalReceived += int64(len(response.Chunk))
	}

	verifyChunks(t, chunks, 5000, 5)

	if totalReceived != 5000 {
		t.Errorf("Expected to receive 5000 bytes, got %d", totalReceived)
	}
}

func TestGetFileStreamChunkSizes(t *testing.T) {
	tempDir := t.TempDir()
	fs := NewFileService(DefaultMaxChunkSize, DefaultMinChunkSize)

	// Create 10KB test file
	content := make([]byte, 10000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	filePath := createTestFile(t, tempDir, "chunk_test.bin", content)

	testCases := []struct {
		name      string
		chunkSize int32
		expected  int
	}{
		{"1KB chunks", 1024, 10},
		{"2KB chunks", 2048, 5},
		{"5KB chunks", 5120, 2},
		{"Large chunk", 15000, 1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			request := domain.GetFileRequest{
				Path:      filePath,
				ChunkSize: tc.chunkSize,
			}

			chunkCount := 0
			var totalReceived int64

			for response := range fs.GetFileStream(request) {
				if response.Error != nil {
					t.Fatalf(unexpectedErrorMsg, response.Error)
				}
				chunkCount++
				totalReceived += int64(len(response.Chunk))

				// Verify chunk size (except possibly the last chunk)
				if !response.IsLastChunk && int32(len(response.Chunk)) != tc.chunkSize {
					t.Errorf("Expected chunk size %d, got %d", tc.chunkSize, len(response.Chunk))
				}
			}

			if chunkCount != tc.expected {
				t.Errorf("Expected %d chunks, got %d", tc.expected, chunkCount)
			}

			if totalReceived != int64(len(content)) {
				t.Errorf("Expected to receive %d bytes, got %d", len(content), totalReceived)
			}
		})
	}
}

func TestGetFileStreamContentVerification(t *testing.T) {
	tempDir := t.TempDir()
	fs := NewFileService(DefaultMaxChunkSize, DefaultMinChunkSize)

	originalContent := []byte("The quick brown fox jumps over the lazy dog. " +
		"This is a test file for verifying content transmission.")
	filePath := createTestFile(t, tempDir, "content_test.txt", originalContent)

	request := domain.GetFileRequest{
		Path:      filePath,
		ChunkSize: 50, // Small chunks for multiple chunks
	}

	var receivedContent []byte
	var lastOffset int64

	for response := range fs.GetFileStream(request) {
		if response.Error != nil {
			t.Fatalf(unexpectedErrorMsg, response.Error)
		}

		// Verify offset is sequential
		if response.Offset != lastOffset {
			t.Errorf("Expected offset %d, got %d", lastOffset, response.Offset)
		}

		receivedContent = append(receivedContent, response.Chunk...)
		lastOffset += int64(len(response.Chunk))
	}

	// Verify complete content matches
	if string(receivedContent) != string(originalContent) {
		t.Error("Content mismatch between original and received")
	}
}

func TestGetFileStreamEarlyTermination(t *testing.T) {
	tempDir := t.TempDir()
	fs := NewFileService(DefaultMaxChunkSize, DefaultMinChunkSize)

	// Create large test file
	content := make([]byte, 10000)
	for i := range content {
		content[i] = byte(i % 256)
	}
	filePath := createTestFile(t, tempDir, "early_term_test.bin", content)

	request := domain.GetFileRequest{
		Path:      filePath,
		ChunkSize: 1000,
	}

	chunkCount := 0
	maxChunks := 3

	for response := range fs.GetFileStream(request) {
		if response.Error != nil {
			t.Fatalf(unexpectedErrorMsg, response.Error)
		}

		chunkCount++

		if chunkCount >= maxChunks {
			break
		}
	}

	if chunkCount != maxChunks {
		t.Errorf("Expected to receive %d chunks, got %d", maxChunks, chunkCount)
	}
}

func BenchmarkGetFileStream(b *testing.B) {
	tempDir := b.TempDir()
	fs := NewFileService(DefaultMaxChunkSize, DefaultMinChunkSize)

	// Create 1MB test file
	content := make([]byte, 1024*1024)
	for i := range content {
		content[i] = byte(i % 256)
	}
	filePath := filepath.Join(tempDir, "benchmark.bin")
	err := os.WriteFile(filePath, content, 0644)
	if err != nil {
		b.Fatalf(testFileCreateError, err)
	}

	request := domain.GetFileRequest{
		Path:      filePath,
		ChunkSize: int32(DefaultChunkSize),
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for response := range fs.GetFileStream(request) {
			if response.Error != nil {
				b.Fatalf(unexpectedErrorMsg, response.Error)
			}
		}
	}
}
