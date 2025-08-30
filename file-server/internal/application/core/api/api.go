package api

import (
	"context"
	"fileserver/internal/application/core/domain"
	"fileserver/internal/application/core/service"
	"iter"
)

type Application struct {
	fileService service.FileService
}

func NewApplication() *Application {
	return &Application{}
}

func (a Application) ListFiles(ctx context.Context, fileserver domain.ListdirRequest) (domain.ListdirResponse, error) {
	return a.fileService.Listdir(fileserver)
}

func (a *Application) GetFileStream(r domain.GetFileRequest) iter.Seq[domain.GetFileResponse] {
	return a.fileService.GetFileStream(r)
}
func (a Application) PutFile(ctx context.Context, fileserver <-chan domain.PutFileRequest) {
	a.fileService.PutFileStream(ctx, fileserver)
}
func (a Application) CompressDirectory(ctx context.Context, fileserver domain.CompressDirectoryRequest) (domain.CompressDirectoryResponse, error) {
	return domain.CompressDirectoryResponse{}, nil
}

func (a Application) GetFileInfo(ctx context.Context, req domain.GetFileRequest) (domain.GetFileResponse, error) {
	return a.fileService.GetFileInfo(ctx, req)
}

func (a Application) Ping(ctx context.Context) (string, error) {
	return "pong", nil
}

func (a Application) GetFileRange(ctx context.Context, getResponse <-chan domain.GetFileRangeRequest, sendRequest chan<- domain.GetFileRangeResponse) error {
	return a.fileService.GetFileRange(ctx, getResponse, sendRequest)
}
