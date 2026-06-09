package domain

import (
	"fmt"
	"strings"
)

type ServerStatus string

const (
	ServerStatusOnline  ServerStatus = "online"
	ServerStatusOffline ServerStatus = "offline"
	ServerStatusError   ServerStatus = "error"
)

// add cache for path

type ServerPage struct {
	Files []string `json:"files"`
	Dirs  []string `json:"dirs"`
}

type GetFileResponse struct {
	Content    []byte `json:"content"`
	ToralSize  int64  `json:"tootal_size"`
	ContenType string `json:"content_type"`
}

type GetFileRangeResponse struct {
	Chunk          []byte `json:"chunk"`           // The content of the file chunk
	TotalSize      int64  `json:"total_size"`      // Total size of the file
	ContentRange   string `json:"content_range"`   // Content-Range header value
	IsLastChunk    bool   `json:"is_last_chunk"`   // Indicates if this is the last chunk of the file
	PartialContent bool   `json:"partial_content"` // Indicates if the response is partial content (HTTP 206)
	ChunkIndex     int64  `json:"chunk_index"`     // Index of the current chunk

}

type GetFileRangeRequest struct {
	Path      string `json:"path"`       // The file path to get
	ChunkSize int64  `json:"chunk_size"` // Size of the chunk being returned
	StartByte int64  `json:"start_byte"` // Starting byte position for the file content
	EndByte   int64  `json:"end_byte"`   // Ending byte position for the file content
}

func (r *GetFileRangeRequest) ParseContentRange(contentRange string) error {
	// Example Content-Range: bytes 0-1023/2048
	var start, end int64
	if !strings.HasPrefix(contentRange, "bytes=") {
		return fmt.Errorf("invalid content range format")
	}
	contentRange = strings.TrimPrefix(contentRange, "bytes=")
	_, err := fmt.Sscanf(contentRange, "%d-%d", &start, &end)
	if err != nil {
		return err
	}
	r.StartByte = start
	r.EndByte = end
	r.ChunkSize = end - start + 1
	return nil

}

type Server struct {
	Name     string       `json:"name"`
	ID       uint64       `json:"id"`
	HostName string       `json:"host_name"`
	Port     int          `json:"port"`
	Status   ServerStatus `json:"status"`
}

type InitUploadChunkRequest struct {
	FileName    string `json:"fileName"`
	FileSize    int64  `json:"fileSize"`
	TotalChunks int    `json:"totalChunks"`
	Path        string `json:"path"`
}

type UploadChunkRequest struct {
	UploadId    string `json:"uploadId"`
	Chunk       []byte `json:"chunk"`
	ChunkIndex  int    `json:"chunkIndex"`
	TotalChunks int    `json:"totalChunks"`
}
