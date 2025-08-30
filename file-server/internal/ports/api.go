package ports

import (
	"context"
	"fileserver/internal/application/core/domain"
	"iter"
)

type FileserverAPI interface {
	ListFiles(ctx context.Context, fileserver domain.ListdirRequest) (domain.ListdirResponse, error)
	GetFileStream(r domain.GetFileRequest) iter.Seq[domain.GetFileResponse]
	PutFile(ctx context.Context, fileChan <-chan domain.PutFileRequest)
	CompressDirectory(ctx context.Context, fileserver domain.CompressDirectoryRequest) (domain.CompressDirectoryResponse, error)
	Ping(ctx context.Context) (string, error)
	GetFileInfo(ctx context.Context, req domain.GetFileRequest) (domain.GetFileResponse, error)
	GetFileRange(ctx context.Context, getRequest <-chan domain.GetFileRangeRequest, sendResponse chan<- domain.GetFileRangeResponse) error
}
