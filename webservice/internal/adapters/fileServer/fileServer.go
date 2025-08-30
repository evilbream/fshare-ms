package fileserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"webservice/internal/adapters/fileServer/converter"
	"webservice/internal/application/core/domain"

	"github.com/evilbream/proto/golang/fs"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	MAX_ALLOWED_CHUNK_SIZE = 3.5 * 1024 * 1024 // 3.5 Mb  // max allowed for grpc is 4
)

type Adapter struct {
	client fs.FileServerClient
}

func generateStreamID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func NewAdapter(fileServerUrl string) (*Adapter, error) {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials())) // disables tls handshake duaring connection
	conn, err := grpc.NewClient(fileServerUrl, opts...)
	if err != nil {
		return nil, err
	}
	client := fs.NewFileServerClient(conn)
	log.Printf("Created connect point for file server at %s", fileServerUrl)
	return &Adapter{client: client}, nil
}

func (a *Adapter) Close() error {
	if a.client == nil {
		return nil
	}
	if conn, ok := a.client.(interface{ Close() error }); ok {
		return conn.Close()
	}
	return nil
}

func (a *Adapter) Ping(ctx context.Context) error {
	pong, err := a.client.Ping(ctx, &fs.PingServerRequest{})
	if err != nil {
		return err
	}
	log.Printf("Ping response: %s", pong.Message)
	return nil
}

func (a *Adapter) Listdir(ctx context.Context, path string) (domain.ServerPage, error) {
	res, err := a.client.Listdir(ctx, &fs.ListdirRequest{
		Path:           path,
		ListDotEntries: false, // do not list dot entries
	})
	if err != nil {
		return domain.ServerPage{}, err
	}

	return converter.ListdirResponse(res), nil
}

func (a *Adapter) GetFileToMemory(ctx context.Context, path string) ([]byte, error) {
	stream, err := a.client.GetFile(ctx, &fs.GetFileRequest{
		Path: path,
	})
	if err != nil {
		return nil, err
	}

	var fileData []byte
	for {
		chunk, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(fileData) == 0 {
			fileData = make([]byte, 0, chunk.TotalSize)
		}
		fileData = append(fileData, chunk.Chunk...)
	}
	return fileData, nil
}

func (a *Adapter) GetFileStream(ctx context.Context, path string) {
	log.Println("GetFileStream is not implemented in the file server adapter")
}

func (a *Adapter) PutFile(ctx context.Context, path string, data []byte) error {
	stream, err := a.client.PutFile(ctx)
	if err != nil {
		return fmt.Errorf("failed to create PutFile stream: %w", err)
	}

	for start := 0; start < len(data); start += MAX_ALLOWED_CHUNK_SIZE {
		end := min(start+MAX_ALLOWED_CHUNK_SIZE, len(data))
		chunk := data[start:end]
		putFileRequest := &fs.PutFileRequest{

			Path:        path,
			Offset:      0,
			IsLastChunk: int64(len(data)) == int64(end),
			Chunk:       chunk,
			TotalSize:   int64(len(data)),
		}

		if err := stream.Send(putFileRequest); err != nil {
			return fmt.Errorf("failed to send file ")
		}
	}

	_, err = stream.CloseAndRecv()
	if err != nil {
		return fmt.Errorf("failed to close PutFile stream: %w", err)
	}
	log.Printf("File %s uploaded successfully", path)
	return nil

}

// PutFileStream initiates a streaming file upload to the server.
// returns a unique stream ID and a channel to send file chunks. File chunks should be send in correct order
func (a *Adapter) PutFileStream(ctx context.Context, filepath string) (string, chan<- []byte, error) {
	stream, err := a.client.PutFile(ctx)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create PutFile stream: %w", err)
	}
	streamUid := generateStreamID()
	log.Printf("Starting file upload stream with ID: %s", streamUid)
	fileDataChan := make(chan []byte)
	go func() {
		for {
			select {
			case <-ctx.Done():
				log.Printf("File upload stream %s cancelled", streamUid)
				return
			case fileData, ok := <-fileDataChan:

				if !ok {
					log.Printf("File upload stream %s closed, end of the file", streamUid)
					_, err := stream.CloseAndRecv()
					if err != nil {
						log.Printf("Failed to close file upload stream %s: %v", streamUid, err)
					}
					return
				}
				puFileRequest := &fs.PutFileRequest{
					Path:  filepath,
					Chunk: fileData,
				}
				if err := stream.Send(puFileRequest); err != nil {
					log.Printf("Failed to send file data: %v", err)
					return
				}
			}
		}
	}()

	return streamUid, fileDataChan, nil

}

func (a *Adapter) GetFileInfo(ctx context.Context, path string) (domain.GetFileResponse, error) {
	getFileResponse, err := a.client.GetFileInfo(ctx, &fs.GetFileRequest{Path: path})
	if err != nil {
		return domain.GetFileResponse{}, err
	}
	return converter.GetFileResponse(getFileResponse), nil
}
