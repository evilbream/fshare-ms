package domain

type ListdirRequest struct {
	Path           string `json:"path"`             // The directory path to list files from
	ListDotEntries bool   `json:"list_dot_entries"` // Whether to include hidden files (starting with dot)
}

type ListdirResponse struct {
	Files   []string `json:"files"`   // List of file names in the directory
	Folders []string `json:"folders"` // List of folder names in the directory
}

type GetFileRequest struct {
	Path      string `json:"path"`       // The file path to get
	ChunkSize int32  `json:"chunk_size"` // Size of the chunk being returned
}

type GetFileResponse struct {
	Chunk       []byte `json:"chunk"`         // The content of the file chunk
	TotalSize   int64  `json:"total_size"`    // Total size of the file
	Offset      int64  `json:"offset"`        // Offset for the file content
	IsLastChunk bool   `json:"is_last_chunk"` // Indicates if this is the last chunk of the file
	Error       error  // Error if any occurred during file retrieval
	ContentType string `json:"content_type"` // MIME type of the file
}

type GetFileRangeRequest struct {
	Path      string `json:"path"`       // The file path to get
	ChunkSize int64  `json:"chunk_size"` // Size of the chunk being returned
	StartByte int64  `json:"start_byte"` // Starting byte position for the file content
	EndByte   int64  `json:"end_byte"`   // Ending byte position for the file content

}

type GetFileRangeResponse struct {
	Chunk          []byte `json:"chunk"`           // The content of the file chunk
	TotalSize      int64  `json:"total_size"`      // Total size of the file
	ContentRange   string `json:"content_range"`   // Content-Range header value
	IsLastChunk    bool   `json:"is_last_chunk"`   // Indicates if this is the last chunk of the file
	PartialContent bool   `json:"partial_content"` // Indicates if the response is partial content (HTTP 206)
	ChunkIndex     int64  `json:"chunk_index"`     // Index of the current chunk

}

type PutFileRequest struct {
	Path        string `json:"path"`          // The file path to save the file
	TotalSize   int64  `json:"total_size"`    // Total size of the file
	Offset      int64  `json:"offset"`        // Offset for the file content
	IsLastChunk bool   `json:"is_last_chunk"` // Indicates if this is the last chunk of the file
	Chunk       []byte `json:"chunk"`         // The content of the file chunk
}

type PutFileResponse struct {
	Success bool `json:"success"` // Indicates if the file was successfully saved
}

type CompressDirectoryRequest struct {
	Path      string `json:"path"`      // The directory path to compress
	Algorithm string `json:"algorithm"` // Compression algorithm (e.g., "zip", "tar")
}

type CompressDirectoryResponse struct {
	CompressedFilePath string `json:"compressed_file_path"` // Path to the compressed file
	Success            bool   `json:"success"`              // Indicates if the compression was successful
}

type InvalidPathError struct {
	Message string
}

func (e InvalidPathError) Error() string {
	return e.Message
}

type PermissionDeniedError struct {
	Message string
}

func (e PermissionDeniedError) Error() string {
	return e.Message
}
