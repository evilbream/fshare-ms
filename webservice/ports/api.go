package ports

import (
	"context"
	"io"
	"webservice/internal/application/core/domain"
)

type ServerPort interface {
	AddServer(ctx context.Context, server domain.Server) (domain.Server, error)
	GetServer(ctx context.Context, id uint64) (domain.Server, error)
	RemoveServer(ctx context.Context, id uint64) error
	ListServers(ctx context.Context) ([]domain.Server, error)
	UpdateServer(ctx context.Context, server domain.Server) (domain.Server, error)
	PingServer(ctx context.Context, id uint64) error
	ListDirectory(ctx context.Context, id uint64, path string) (domain.ServerPage, error)
	GetFile(ctx context.Context, id uint64, path string) (domain.GetFileResponse, error)
	PutFile(ctx context.Context, id uint64, path string, filedata io.ReadCloser) error
	ExecuteCMD(ctx context.Context, id uint64, command domain.Command) (string, error)
	InitChunkStream(ctx context.Context, serverID uint64, initChunkUploadReq domain.InitUploadChunkRequest) (string, error)
	ChunkStream(ctx context.Context, serverID uint64, uploadChunkRequest domain.UploadChunkRequest) error
	GetFileInfo(ctx context.Context, id uint64, path string) (domain.GetFileResponse, error)
	GetFileRange(ctx context.Context, id uint64, path string, start, end int64) (domain.GetFileRangeResponse, error)
	//PutFileStream(ctx context.Context, id uint64, path string) (chan []byte, error) // асинхронная функция для загрузки файла
	// асинхронная функция которая принимает параметры инициалоимзации и вовзарашщает канала
	// в адльнейшем из эжтого канала до момента дон идет записьв файл в канал только байты.
}
