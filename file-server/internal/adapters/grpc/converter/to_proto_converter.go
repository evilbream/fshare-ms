package converter

import (
	"fileserver/internal/application/core/domain"

	"github.com/evilbream/proto/golang/fs"
)

func ListFileResponseToProto(res *domain.ListdirResponse) *fs.ListdirResponse {
	return &fs.ListdirResponse{
		Files: res.Files,
		Dirs:  res.Folders,
	}
}

func GetFileResponseToProto(res *domain.GetFileResponse) *fs.GetFileResponse {
	return &fs.GetFileResponse{
		Chunk:       res.Chunk,
		IsLastChunk: res.IsLastChunk,
		Offset:      res.Offset,
		TotalSize:   res.TotalSize,
		ContentType: res.ContentType,
	}
}

func GetRangeResponseToProto(res *domain.GetFileRangeResponse) *fs.GetRangeResponse {
	return &fs.GetRangeResponse{
		Chunk:          res.Chunk,
		TotalSize:      res.TotalSize,
		ContentRange:   res.ContentRange,
		IsLastChunk:    res.IsLastChunk,
		ChunkIndex:     res.ChunkIndex,
		PartialContent: res.PartialContent,
	}
}
