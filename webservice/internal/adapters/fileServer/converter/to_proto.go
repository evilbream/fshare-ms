package converter

import (
	"webservice/internal/application/core/domain"

	"github.com/evilbream/proto/golang/fs"
)

func GetFileRangeResponse(r *fs.GetRangeResponse) domain.GetFileRangeResponse {
	return domain.GetFileRangeResponse{
		Chunk:          r.Chunk,
		TotalSize:      r.TotalSize,
		ContentRange:   r.ContentRange,
		IsLastChunk:    r.IsLastChunk,
		PartialContent: r.PartialContent,
	}
}

func GetFileRangeRequest(r domain.GetFileRangeRequest) *fs.GetRangeRequest {
	return &fs.GetRangeRequest{
		Path:      r.Path,
		StartByte: r.StartByte,
		EndByte:   r.EndByte,
	}
}
