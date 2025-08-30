package converter

import (
	"fileserver/internal/application/core/domain"

	"github.com/evilbream/proto/golang/fs"
)

func ListFileRequestToDomain(req *fs.ListdirRequest) domain.ListdirRequest {
	return domain.ListdirRequest{
		Path:           req.Path,
		ListDotEntries: req.ListDotEntries,
	}
}

func GetFileRequestToDomain(req *fs.GetFileRequest) domain.GetFileRequest {
	var chunkSize int32
	if req.ChunkSize != nil {
		chunkSize = *req.ChunkSize
	}
	return domain.GetFileRequest{
		Path:      req.Path,
		ChunkSize: chunkSize,
	}
}

func PutFileRequestToDomain(req *fs.PutFileRequest) domain.PutFileRequest {
	return domain.PutFileRequest{
		Path:        req.Path,
		Chunk:       req.Chunk,
		IsLastChunk: req.IsLastChunk,
		Offset:      req.Offset,
		TotalSize:   req.TotalSize,
	}
}

func GetRangeRequestToDomain(req *fs.GetRangeRequest) domain.GetFileRangeRequest {
	return domain.GetFileRangeRequest{
		Path:      req.Path,
		StartByte: req.StartByte,
		EndByte:   req.EndByte,
	}

}
