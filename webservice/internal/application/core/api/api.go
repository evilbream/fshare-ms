package api

import (
	"context"
	"io"
	"webservice/internal/application/core/domain"
	"webservice/internal/application/core/service"
	"webservice/ports"
)

type Application struct {
	serverService     *service.ServerService
	fileServerService *service.FileServerService
}

func NewApplication(repo ports.ServerRepository) *Application { // application also should have grpc
	serverService := service.NewServerService(repo)
	fileServerService := service.NewFileServerService(serverService)
	return &Application{
		serverService:     serverService,
		fileServerService: fileServerService,
	}
}

func (a *Application) AddServer(ctx context.Context, server domain.Server) (domain.Server, error) {
	return a.serverService.AddServer(ctx, server)
}
func (a *Application) RemoveServer(ctx context.Context, id uint64) error {
	return a.serverService.RemoveServer(ctx, id)
}
func (a *Application) ListServers(ctx context.Context) ([]domain.Server, error) {
	return a.serverService.ListServers(ctx)
}
func (a *Application) UpdateServer(ctx context.Context, server domain.Server) (domain.Server, error) {
	return a.serverService.UpdateServer(ctx, server)
}

func (a *Application) GetServer(ctx context.Context, id uint64) (domain.Server, error) {
	return a.serverService.GetServer(ctx, id)
}

func (a *Application) PingServer(ctx context.Context, id uint64) error {
	return a.fileServerService.PingServer(ctx, id)
}

func (a *Application) ListDirectory(ctx context.Context, id uint64, path string) (domain.ServerPage, error) {
	return a.fileServerService.ListDirectory(ctx, id, path)
}

func (a *Application) GetFile(ctx context.Context, id uint64, path string) (domain.GetFileResponse, error) {
	return a.fileServerService.GetFile(ctx, id, path)
}

func (a *Application) ExecuteCMD(ctx context.Context, id uint64, command domain.Command) (string, error) {
	// Implement command execution logic here
	// This is a placeholder implementation
	return "Command executed successfully", nil
}

func (a *Application) PutFile(ctx context.Context, id uint64, path string, filedata io.ReadCloser) error {
	return a.fileServerService.PutFile(ctx, id, path, filedata)
}

func (a *Application) InitChunkStream(ctx context.Context, serverID uint64, initChunkUploadReq domain.InitUploadChunkRequest) (string, error) {
	return a.fileServerService.InitChunkStream(ctx, serverID, initChunkUploadReq)
}

func (a *Application) ChunkStream(ctx context.Context, serverID uint64, uploadChunkRequest domain.UploadChunkRequest) error {
	return a.fileServerService.PutChunk(ctx, serverID, uploadChunkRequest)
}

func (a *Application) GetFileInfo(ctx context.Context, id uint64, path string) (domain.GetFileResponse, error) {
	return a.fileServerService.GetFileInfo(ctx, id, path)
}

func (a *Application) GetFileRange(ctx context.Context, id uint64, path string, start, end int64) (domain.GetFileRangeResponse, error) {
	return a.fileServerService.GetFileRange(ctx, id, path, start, end)
}
