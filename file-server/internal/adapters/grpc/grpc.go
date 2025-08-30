package grpc

import (
	"context"
	"fileserver/internal/adapters/grpc/converter"
	"fileserver/internal/application/core/domain"
	"io"
	"log"
	"path/filepath"
	"sync"

	"github.com/evilbream/proto/golang/fs"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	MAX_ALLOWED_CHUNK_SIZE = 3.5 * 1024 * 1024 // 3.5 Mb  // max allowed for grpc is 4
)

func (a *Adapter) Ping(ctx context.Context, req *fs.PingServerRequest) (*fs.PingServerResponse, error) {
	pong, err := a.api.Ping(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Unavailable, "Ping failed: %v", err)
	}
	return &fs.PingServerResponse{
		Message: pong,
	}, nil
}

func (a *Adapter) Listdir(ctx context.Context, req *fs.ListdirRequest) (*fs.ListdirResponse, error) {
	files, err := a.api.ListFiles(ctx, converter.ListFileRequestToDomain(req))
	if err != nil {
		return nil, status.Error(codes.Unavailable, err.Error())
	}
	return converter.ListFileResponseToProto(&files), nil
}

func (a *Adapter) GetFile(req *fs.GetFileRequest, stream fs.FileServer_GetFileServer) error {
	log.Printf("[INFO] GetFile: started sending file %s", req.Path)
	domainReq := converter.GetFileRequestToDomain(req)
	for fileResponse := range a.api.GetFileStream(domainReq) {
		if fileResponse.Error != nil {
			return fileResponse.Error
		}
		if err := stream.Send(converter.GetFileResponseToProto(&fileResponse)); err != nil {
			return err
		}

		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		default:
			// Continue sending chunks
		}

		if fileResponse.IsLastChunk {
			log.Printf("[INFO] GetFile: finished sending file %s", req.Path)
		}

	}
	return nil
}

func (a *Adapter) PutFile(stream fs.FileServer_PutFileServer) error {
	log.Printf("[INFO] PutFile: started receiving new file")

	putFileChan := make(chan domain.PutFileRequest)
	defer close(putFileChan)
	wg := &sync.WaitGroup{}
	var success bool = true
	wg.Add(1)
	go func() {
		defer wg.Done()
		a.api.PutFile(stream.Context(), putFileChan)

	}()
	for {
		req, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				log.Printf("[INFO] PutFile: finished receiving file")
				close(putFileChan) // Close the channel to signal completion
				success = true
				break
			} else {
				log.Printf("[INFO] PutFile: failed to receive file, cause %v", err)
				success = false
				break
			}
		}

		if req == nil {
			log.Printf("[ERROR] PutFile: received nil request")
			close(putFileChan) // Close the channel to signal completion
			return status.Errorf(codes.InvalidArgument, "Received nil request")
		}
		putFileChan <- converter.PutFileRequestToDomain(req)
		if req.IsLastChunk {
			log.Printf("[INFO] PutFile: finished receiving file ../%s", filepath.Base(req.Path))
			close(putFileChan) // Close the channel to signal completion
			break
		}
	}
	wg.Wait() // Wait for the PutFile goroutine to finish
	return stream.SendAndClose(&fs.PutFileResponse{
		Success: success,
	})
}

func (a *Adapter) GetFileInfo(ctx context.Context, req *fs.GetFileRequest) (*fs.GetFileResponse, error) {
	domainReq := converter.GetFileRequestToDomain(req)
	getFileResponse, err := a.api.GetFileInfo(context.Background(), domainReq)
	if err != nil {
		return nil, err
	}
	return converter.GetFileResponseToProto(&getFileResponse), nil
}

func (a *Adapter) RangeFile(stream fs.FileServer_RangeFileServer) error {
	log.Printf("[INFO] RangeFile: started streaming file, using range requests")
	getFileChan := make(chan domain.GetFileRangeRequest)
	sendFileChan := make(chan domain.GetFileRangeResponse)
	defer close(getFileChan)
	defer close(sendFileChan)
	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		a.api.GetFileRange(stream.Context(), getFileChan, sendFileChan)
	}()

	go readClientData(stream, getFileChan)

	err := sendDataToClient(stream, sendFileChan)
	if err != nil {
		return err
	}
	wg.Wait()
	return nil
}
