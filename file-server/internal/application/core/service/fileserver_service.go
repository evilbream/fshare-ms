package service

import (
	"bufio"
	"context"
	"errors"
	"fileserver/internal/application/core/domain"
	"fileserver/internal/pkg/utils"
	"fmt"
	"io"
	"iter"
	"log"
	"net/http"
	"os"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	DefaultMaxChunkSize = 3.5 * 1024 * 1024 // 3.5 MB, max 4 for grpc
	DefaultMinChunkSize = 1024              // 1 KB
	DefaultChunkSize    = 1024 * 1024 * 1   // (1 mb default chunk size if not specified or out of bounds)
)

type FileService struct {
}

func detectContentType(data []byte) string {
	return http.DetectContentType(data)
}

func calculateOptimalBufferSize(fileSize int64) int {
	switch {
	case fileSize < 1024*1024: // < 1MB
		return 4 * 1024 // 4KB buffer
	case fileSize < 100*1024*1024: // < 100MB
		return 64 * 1024 // 64KB buffer
	case fileSize < 1024*1024*1024: // < 1GB
		return 256 * 1024 // 256KB buffer
	default: // > 1GB
		return 1024 * 1024 // 1MB buffer
	}
}

func NewFileService(maxChunk, minChunk int64) *FileService {
	return &FileService{}
}

func fsErrorHandler(err error, message ...string) error {
	switch {
	case errors.Is(err, os.ErrPermission):
		return domain.PermissionDeniedError{Message: "Permission denied: " + strings.Join(message, " ") + err.Error()}
	case errors.Is(err, os.ErrNotExist):
		return domain.InvalidPathError{Message: "Path does not exist: " + strings.Join(message, " ") + err.Error()}
	case errors.Is(err, os.ErrInvalid):
		return domain.InvalidPathError{Message: "Invalid path: " + strings.Join(message, " ") + err.Error()}
	default:
		return err
	}
}

func (fs *FileService) Listdir(r domain.ListdirRequest) (domain.ListdirResponse, error) {
	if r.Path == "" {
		return domain.ListdirResponse{}, domain.InvalidPathError{Message: "Path cannot be empty"}
	}
	entries, err := os.ReadDir(r.Path)
	if err != nil {
		log.Default().Printf("[ERROR] Listdir: failed to read dir %s: %v", r.Path, err)
		return domain.ListdirResponse{}, fsErrorHandler(err)
	}

	files := make([]string, 0)
	folders := make([]string, 0)
	for _, entry := range entries {
		if !r.ListDotEntries {
			if strings.HasPrefix(entry.Name(), ".") {
				continue
			}
		}
		if entry.IsDir() {
			folders = append(folders, entry.Name())
		} else {
			files = append(files, entry.Name())
		}
	}
	return domain.ListdirResponse{
		Files:   files,
		Folders: folders,
	}, nil
}

func (fs *FileService) GetFileStream(r domain.GetFileRequest) iter.Seq[domain.GetFileResponse] {
	return func(yield func(domain.GetFileResponse) bool) {
		if r.Path == "" {
			log.Printf("[ERROR] GetFile: Path cannot be empty")
			yield(domain.GetFileResponse{Error: status.Errorf(codes.InvalidArgument, "Path cannot be empty")})
			return
		}
		file, err := os.Open(r.Path)
		if err != nil {
			yield(domain.GetFileResponse{Error: status.Errorf(codes.NotFound, "Failed to open file: %v", err)})
			return
		}
		defer file.Close()

		if r.ChunkSize <= 0 {
			r.ChunkSize = DefaultMaxChunkSize
		}

		fileInfo, err := file.Stat()
		if err != nil {
			yield(domain.GetFileResponse{Error: status.Errorf(codes.Internal, "Failed to stat file: %v", err)})
			log.Printf("[ERROR] GetFile: failed to stat file %s: %v", r.Path, err)
			return
		}

		totalSize := fileInfo.Size()
		isLastChunk := false
		var contentType string

		buffer := make([]byte, r.ChunkSize)
		var offset int64 = 0

		for {
			bytesRead, err := file.Read(buffer)
			if err != nil {
				if errors.Is(err, io.EOF) {
					return
				}
				yield(domain.GetFileResponse{Error: status.Errorf(codes.Internal, "Failed to read file %v", fsErrorHandler(err))})
				return
			}
			if bytesRead == 0 {
				return // end of the file
			}

			if contentType == "" {
				contentType = detectContentType(buffer[:bytesRead])
			}

			chunk := make([]byte, bytesRead)
			copy(chunk, buffer[:bytesRead])

			isLastChunk = offset+int64(bytesRead) >= totalSize

			res := domain.GetFileResponse{
				Chunk:       chunk,
				TotalSize:   totalSize,
				Offset:      offset,
				IsLastChunk: isLastChunk,
				ContentType: contentType,
			}

			if !yield(res) {
				return // stop if yield returns false
			}

			offset += int64(bytesRead)

		}
	}

}

func (fs *FileService) putFileClean(file *os.File, writer *bufio.Writer) error {
	if writer != nil {
		if err := writer.Flush(); err != nil { // Ensure all data is written
			file.Close()
			os.Remove(file.Name()) // Clean up if flush fails
			return fsErrorHandler(err, "Failed to flush writer")
		}
	}
	if file != nil {
		if err := file.Sync(); err != nil { // Ensure data is flushed to disk
			file.Close()
			os.Remove(file.Name()) // Clean up if flush fails
			return fsErrorHandler(err, "Failed to sync file")
		}
		file.Close()
	}

	return nil
}

func (fs *FileService) PutFileStream(ctx context.Context, rChan <-chan domain.PutFileRequest) {
	var (
		file   *os.File
		writer *bufio.Writer
		err    error
	)

	for {
		select {
		case req, ok := <-rChan:
			if !ok {
				if err := fs.putFileClean(file, writer); err != nil {
					log.Printf("[ERROR] PutFile: failed to clean up file: %v", err)
				}
				return
			}

			if file == nil {
				if _, err := os.Stat(req.Path); err == nil {
					log.Printf("[INFO] PutFile: file %s already exists, creating a new filename instead of", req.Path)
					req.Path, err = utils.CreateUniqueFilename(req.Path)
					if err != nil {
						log.Printf("[ERROR] PutFile: failed to create unique filename: %v", err)
						return
					}
				} else if !errors.Is(err, os.ErrNotExist) {
					log.Printf("Failed to upload file %s: %v", req.Path, err)
					return
				}

				file, err = os.Create(req.Path)
				if err != nil {
					log.Printf("[ERROR] PutFile: failed to create file %s: %v", req.Path, err)
					return
				}
				writer = bufio.NewWriterSize(file, calculateOptimalBufferSize(req.TotalSize))
			}

			_, err := writer.Write(req.Chunk)
			if err != nil {
				os.Remove(file.Name()) // Clean up if write fails
				log.Printf("[ERROR] PutFile: failed to write chunk to file %s: %v", req.Path, err)
				return
			}

			if req.IsLastChunk {
				if err := fs.putFileClean(file, writer); err != nil {
					log.Printf("[ERROR] PutFile: failed to clean up file: %v", err)
				}
				return
			}
		case <-ctx.Done():
			if file != nil {
				file.Close()
				os.Remove(file.Name()) // Clean up if context is done
			}
		}
	}
}

func (fs *FileService) GetFileInfo(ctx context.Context, req domain.GetFileRequest) (domain.GetFileResponse, error) {
	if req.Path == "" {
		return domain.GetFileResponse{}, domain.InvalidPathError{Message: "Path cannot be empty"}
	}

	file, err := os.Open(req.Path)
	if err != nil {
		return domain.GetFileResponse{}, fsErrorHandler(err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return domain.GetFileResponse{}, fsErrorHandler(err)
	}
	if fileInfo.IsDir() {
		return domain.GetFileResponse{}, domain.InvalidPathError{Message: "Path is a directory, not a file"}
	}

	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return domain.GetFileResponse{}, fsErrorHandler(err)
	}
	contentType := detectContentType(buffer[:n])

	return domain.GetFileResponse{
		TotalSize:   fileInfo.Size(),
		ContentType: contentType,
	}, nil

}

func (fs *FileService) GetFileRange(ctx context.Context, getRequest <-chan domain.GetFileRangeRequest, sendResponse chan<- domain.GetFileRangeResponse) error {
	var totalSize int64
	for {
		select {
		case req, ok := <-getRequest:
			if !ok {
				return nil
			}
			if req.Path == "" {
				err := status.Errorf(codes.InvalidArgument, "Path cannot be empty")
				return err
			}
			file, err := os.Open(req.Path)
			if err != nil {
				return status.Errorf(codes.NotFound, "Failed to open file: %v", err)
			}
			defer file.Close()
			if totalSize == 0 {
				fileInfo, err := file.Stat()
				if err != nil {
					file.Close()
					return status.Errorf(codes.Internal, "Failed to stat file: %v", err)
				}
				totalSize = fileInfo.Size()
			}
			if req.StartByte < 0 {
				req.StartByte = 0
			}
			if req.EndByte >= totalSize {
				req.EndByte = totalSize - 1
			}

			readed, err := utils.ReadFileRange(file, req.StartByte, req.EndByte)
			if err != nil {
				file.Close()
				return status.Errorf(codes.Internal, "Failed to read file range: %v", err)
			}

			if len(readed) > DefaultMaxChunkSize {
				chunkIndex := 0
				for i := 0; i < len(readed); i += DefaultMaxChunkSize {
					end := min(len(readed), i+DefaultMaxChunkSize)

					response := domain.GetFileRangeResponse{
						Chunk:          readed[i:end],
						TotalSize:      totalSize,
						ContentRange:   fmt.Sprintf("bytes %d-%d/%d", req.StartByte, req.StartByte+int64(len(readed))-1, totalSize),
						PartialContent: true,
						IsLastChunk:    end == len(readed),
						ChunkIndex:     int64(chunkIndex),
					}

					select {
					case sendResponse <- response:
					case <-ctx.Done():
						return ctx.Err()
					}

					chunkIndex++
				}
			} else {

				sendResponse <- domain.GetFileRangeResponse{
					Chunk:        readed,
					TotalSize:    totalSize,
					ContentRange: fmt.Sprintf("bytes %d-%d/%d", req.StartByte, req.EndByte, totalSize),
				}
			}

		case <-ctx.Done():
			return ctx.Err()
		}

	}
}
