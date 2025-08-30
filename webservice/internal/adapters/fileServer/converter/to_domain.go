package converter

import (
	"webservice/internal/application/core/domain"

	"github.com/evilbream/proto/golang/fs"
)

func ListdirResponse(req *fs.ListdirResponse) domain.ServerPage {
	return domain.ServerPage{
		Files: req.Files,
		Dirs:  req.Dirs,
	}
}

func GetFileResponse(resp *fs.GetFileResponse) domain.GetFileResponse {
	return domain.GetFileResponse{
		Content:    resp.Chunk,
		ToralSize:  resp.TotalSize,
		ContenType: resp.ContentType,
	}
}
