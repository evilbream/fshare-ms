// connection with grpc
package service

import (
	"context"
	"fmt"
	"io"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"time"
	fileserver "webservice/internal/adapters/fileServer"
	"webservice/internal/application/core/domain"
)

type FileServerService struct {
	serverService           *ServerService
	adapters                map[uint64]*fileserver.Adapter
	mutex                   sync.RWMutex
	ChunkUploadCh           map[string]chan<- []byte                // uploadId -> channel
	fileUploadChunkCache    map[string]map[int][]byte               // uploadId -> chunkNum -> UploadChunkRequest
	fileUploadLastChunkSend map[string]int                          // uploadId -> last chunk number sent
	rangeManagers           map[string]*fileserver.FileRangeManager // key: serverID-path
}

func NewFileServerService(serverService *ServerService) *FileServerService {
	return &FileServerService{
		serverService: serverService,
		adapters:      make(map[uint64]*fileserver.Adapter),
	}
}

func (fs *FileServerService) getAdapter(ctx context.Context, serverID uint64) (*fileserver.Adapter, error) {
	fs.mutex.RLock()
	if adapter, exists := fs.adapters[serverID]; exists {
		fs.mutex.RUnlock()
		return adapter, nil
	}
	fs.mutex.RUnlock()

	server, err := fs.serverService.GetServer(ctx, serverID)
	if err != nil {
		return nil, fmt.Errorf("failed to get server: %w", err)
	}

	url := fmt.Sprintf("%s:%d", server.HostName, server.Port)
	adapter, err := fileserver.NewAdapter(url)
	if err != nil {
		return nil, fmt.Errorf("failed to create adapter: %w", err)
	}

	fs.mutex.Lock()
	fs.adapters[serverID] = adapter
	fs.mutex.Unlock()

	return adapter, nil
}

func (fs *FileServerService) PingServer(ctx context.Context, serverID uint64) error {
	var finalStatus domain.ServerStatus = domain.ServerStatusOffline
	defer func() {
		fs.serverService.updateServerStatus(serverID, finalStatus)
	}()
	adapter, err := fs.getAdapter(ctx, serverID)
	if err != nil {
		return err
	}

	if err := adapter.Ping(ctx); err != nil {
		return fmt.Errorf("ping failed: %w", err)
	}
	finalStatus = domain.ServerStatusOnline
	return nil
}

func (fs *FileServerService) ListDirectory(ctx context.Context, serverID uint64, path string) (domain.ServerPage, error) {
	adapter, err := fs.getAdapter(ctx, serverID)
	if err != nil {
		return domain.ServerPage{}, err
	}

	page, err := adapter.Listdir(ctx, path)
	if err != nil {
		return domain.ServerPage{}, fmt.Errorf("failed to list directory: %w", err)
	}

	return page, nil
}

func (fs *FileServerService) GetFile(ctx context.Context, serverID uint64, path string) (domain.GetFileResponse, error) {
	adapter, err := fs.getAdapter(ctx, serverID)
	if err != nil {
		return domain.GetFileResponse{}, err
	}

	fileResponse, err := adapter.GetFileToMemory(ctx, path)
	if err != nil {
		return domain.GetFileResponse{}, fmt.Errorf("failed to get file: %w", err)
	}

	return domain.GetFileResponse{
		Content:   fileResponse,
		ToralSize: int64(len(fileResponse)),
	}, nil
}

func (fs *FileServerService) PutFile(ctx context.Context, serverID uint64, path string, filedata io.ReadCloser) error {
	// mvp for smll files
	adapter, err := fs.getAdapter(ctx, serverID)
	if err != nil {
		return err
	}

	readed, err := io.ReadAll(filedata)
	if err != nil {
		return fmt.Errorf("failed to read file data: %w", err)
	}
	if err := adapter.PutFile(ctx, path, readed); err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	return nil
}

func (fs *FileServerService) InitChunkStream(ctx context.Context, serverID uint64, initChunkUploadReq domain.InitUploadChunkRequest) (string, error) {
	adapter, err := fs.getAdapter(ctx, serverID)
	if err != nil {
		return "", err
	}
	filename := filepath.Join(initChunkUploadReq.Path, initChunkUploadReq.FileName)

	streamUid, fileDataChan, err := adapter.PutFileStream(ctx, filename)
	if err != nil {
		return "", err
	}
	fs.mutex.Lock()
	defer fs.mutex.Unlock()
	if fs.ChunkUploadCh == nil {
		fs.ChunkUploadCh = make(map[string]chan<- []byte)
	}
	fs.ChunkUploadCh[streamUid] = fileDataChan

	return streamUid, nil
}

func (fs *FileServerService) tryGetChunkFromCache(uploadChunkRequest domain.UploadChunkRequest, lastChunkNum int, uploadId string) ([]byte, bool) {
	if uploadChunkRequest.ChunkIndex <= lastChunkNum {
		log.Printf("Duplicate chunk number for upload ID %s: %d", uploadId, uploadChunkRequest.ChunkIndex)
		return nil, false // Ignore duplicate chunks
	}

	if fs.fileUploadChunkCache == nil {
		fs.fileUploadChunkCache = make(map[string]map[int][]byte)
	}
	if cachedChunks, exists := fs.fileUploadChunkCache[uploadId]; !exists {
		fs.fileUploadChunkCache[uploadId] = make(map[int][]byte)
	} else if len(cachedChunks) > 0 {
		for num, chunk := range cachedChunks {
			if num == lastChunkNum+1 {
				delete(fs.fileUploadChunkCache[uploadId], num)
				return chunk, true
			}
		}
	}
	return nil, false

}

func (fs *FileServerService) PutChunk(ctx context.Context, serverID uint64, uploadChunkRequest domain.UploadChunkRequest) error {
	uploadId := uploadChunkRequest.UploadId
	fs.mutex.RLock()
	ch, exists := fs.ChunkUploadCh[uploadId]
	fs.mutex.RUnlock()
	if !exists {
		return fmt.Errorf("upload ID not found: %s", uploadId)
	}
	var chunkData []byte
	fs.mutex.RLock()
	lastChunkNum, ok := fs.fileUploadLastChunkSend[uploadId]
	fs.mutex.RUnlock()
	if ok && uploadChunkRequest.ChunkIndex != lastChunkNum+1 {
		fs.mutex.Lock()
		chunkData, ok = fs.tryGetChunkFromCache(uploadChunkRequest, lastChunkNum, uploadId)
		log.Printf("Chunk number out of order for upload ID %s: expected %d, got %d, cachung this chunk", uploadId, lastChunkNum+1, uploadChunkRequest.ChunkIndex)
		fs.fileUploadChunkCache[uploadId][uploadChunkRequest.ChunkIndex] = uploadChunkRequest.Chunk
		if !ok {
			fs.mutex.Unlock()
			return nil // Chunk is cached for later processing
		}
		fs.mutex.Unlock()
	} else {
		chunkData = uploadChunkRequest.Chunk
	}
	if len(chunkData) == 0 {
		return nil // No chunk to send now
	}

	// Send chunk data to the channel
	select {
	case ch <- chunkData:
		// Successfully sent
	case <-ctx.Done():
		return fmt.Errorf("failed to send chunk data, channel might be full or closed, timeoput expired")
	}
	if uploadChunkRequest.ChunkIndex+1 == uploadChunkRequest.TotalChunks {
		log.Printf("All chunks sent for upload ID %s", uploadId)
		fs.FinishChunkUpload(ctx, serverID, uploadId)
	}

	return nil

}

func (fs *FileServerService) FinishChunkUpload(ctx context.Context, serverID uint64, uploadId string) error {
	// close channel
	fs.mutex.Lock()
	defer fs.mutex.Unlock()
	if ch, exists := fs.ChunkUploadCh[uploadId]; exists {
		close(ch)
		delete(fs.ChunkUploadCh, uploadId)
	}
	delete(fs.fileUploadChunkCache, uploadId)
	return nil
}

func (fs *FileServerService) GetFileInfo(ctx context.Context, serverID uint64, path string) (domain.GetFileResponse, error) {
	adapter, err := fs.getAdapter(ctx, serverID)
	if err != nil {
		return domain.GetFileResponse{}, err
	}

	fileResponse, err := adapter.GetFileInfo(ctx, path)
	if err != nil {
		return domain.GetFileResponse{}, fmt.Errorf("failed to get file info: %w", err)
	}
	return fileResponse, nil
}

func (fs *FileServerService) getFileRangeManager(ctx context.Context, serverID uint64, path string, start, end int64) (*fileserver.FileRangeManager, error) {
	pathUid := fmt.Sprintf("%d-%s", serverID, path)

	fs.mutex.RLock()
	if fm, exists := fs.rangeManagers[pathUid]; exists {
		fs.mutex.RUnlock()
		return fm, nil
	}
	fs.mutex.RUnlock()

	fs.mutex.Lock()
	if fs.rangeManagers == nil {
		fs.rangeManagers = make(map[string]*fileserver.FileRangeManager)
	}
	getChan := make(chan domain.GetFileRangeRequest, 1)
	respChan := make(chan domain.GetFileRangeResponse, 1)
	adapterCtx, _ := context.WithTimeout(context.TODO(), 15*time.Minute) // max 15 minutes for file range manager lifecycle (test format)
	fm := fileserver.NewFileRangeManager(adapterCtx, getChan, respChan, pathUid)
	fs.rangeManagers[pathUid] = fm
	fs.mutex.Unlock()

	adapter, err := fs.getAdapter(adapterCtx, serverID)
	if err != nil {
		fs.mutex.Lock()
		delete(fs.rangeManagers, pathUid)
		fs.mutex.Unlock()
		return nil, err
	}
	if err := adapter.SetStream(fm); err != nil {
		fs.mutex.Lock()
		delete(fs.rangeManagers, pathUid)
		fs.mutex.Unlock()
		return nil, err
	}

	go fm.ReceiveFileRange()
	go fm.SendFileRange()

	return fm, nil
}

func sendToChannel(ctx context.Context, requestChannel chan<- domain.GetFileRangeRequest, data domain.GetFileRangeRequest) error {
	select {
	case <-ctx.Done():
		return nil
	case requestChannel <- data:
		return fmt.Errorf("timeout sending data to channel")
	}
}

// wee need uid for each file range manager
func (fs *FileServerService) GetFileRange(ctx context.Context, serverID uint64, path string, start, end int64) (domain.GetFileRangeResponse, error) {
	fm, err := fs.getFileRangeManager(ctx, serverID, path, start, end)
	if err != nil {
		return domain.GetFileRangeResponse{}, err
	}
	go sendToChannel(ctx, fm.GetChan, domain.GetFileRangeRequest{StartByte: start, EndByte: end, Path: path}) // add context to exit there
	var lastChunkIndex int64 = -1
	var partialResponse domain.GetFileRangeResponse
	// add for not continuous payload
	for {
		select {
		case <-ctx.Done():
			return domain.GetFileRangeResponse{}, fmt.Errorf("request cancelled or timed out")
		case resp, ok := <-fm.RespChan:
			if !ok {
				return domain.GetFileRangeResponse{}, fmt.Errorf("response channel closed")
			}
			if !strings.HasPrefix(resp.ContentRange, fmt.Sprintf("bytes %d-%d", start, end)) {
				continue
			}

			if !resp.PartialContent {
				return resp, nil
			}

			if resp.ChunkIndex == lastChunkIndex+1 {
				if partialResponse.Chunk == nil {
					partialResponse = resp
				} else {
					partialResponse.Chunk = append(partialResponse.Chunk, resp.Chunk...)
				}
			}

			if resp.IsLastChunk {
				return partialResponse, nil
			}

		}
	}
}
