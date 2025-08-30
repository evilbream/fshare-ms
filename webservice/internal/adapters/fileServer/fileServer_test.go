package fileserver

import (
	"context"
	"log"
	"testing"

	"github.com/evilbream/proto/golang/fs"
)

func createAdapter(t *testing.T) *Adapter {
	a, err := NewAdapter("127.0.0.1:3001")
	if err != nil {
		t.Fatalf("Failed to create file server adapter: %v", err)
	}
	return a
}

func TestPing(t *testing.T) {
	// Initialize the file server adapter
	a := createAdapter(t)
	defer a.Close()
	ctx := context.Background()

	pong, err := a.client.Ping(ctx, &fs.PingServerRequest{})
	if err != nil {
		t.Fatal(err)
	}
	log.Printf("Ping response: %s", pong.Message)
}

func TestGetFile(t *testing.T) {
	a := createAdapter(t)
	defer a.Close()
	ctx := context.Background()

	filePath := "/home/lilkid/all" // Change this to a valid file path on your file server
	data, err := a.GetFileToMemory(ctx, filePath)
	if err != nil {
		log.Printf("Error getting file: %v", err)
		t.Fatalf("Failed to get file: %v", err)
	}
	log.Printf("Retrieved file of size: %d bytes", len(data))
}
