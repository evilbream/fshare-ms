package fileserver

import (
	"context"
	"errors"
	"io"
	"log"
	"webservice/internal/adapters/fileServer/converter"
	"webservice/internal/application/core/domain"

	"github.com/evilbream/proto/golang/fs"
	"google.golang.org/grpc"
)

type FileRangeManager struct {
	stream   grpc.BidiStreamingClient[fs.GetRangeRequest, fs.GetRangeResponse]
	GetChan  chan domain.GetFileRangeRequest
	RespChan chan domain.GetFileRangeResponse
	ctx      context.Context
	PathUid  string
}

func NewFileRangeManager(ctx context.Context, getChan chan domain.GetFileRangeRequest, respChan chan domain.GetFileRangeResponse, pathUid string) *FileRangeManager {
	return &FileRangeManager{
		GetChan:  getChan,
		RespChan: respChan,
		ctx:      ctx,
		PathUid:  pathUid,
	}
}

func (fm *FileRangeManager) ReceiveFileRange() {
	for {
		select {
		case <-fm.ctx.Done():
			return
		case req, ok := <-fm.GetChan:
			if !ok {
				return
			}
			err := fm.stream.Send(converter.GetFileRangeRequest(req))
			if err != nil {
				log.Printf("Failed to send stream file request: %v", err)
				continue
			}
		}
	}
}

func (fm *FileRangeManager) SendFileRange() error {
	for {
		select {
		case <-fm.ctx.Done():
			close(fm.RespChan)
			return nil
		default:
			resp, err := fm.stream.Recv()
			if err != nil {
				if errors.Is(err, io.EOF) {
					close(fm.RespChan)
					return nil
				}
				return err
			}
			fm.RespChan <- converter.GetFileRangeResponse(resp)
		}
	}
}

// todo add recovery mechanism
func (a *Adapter) SetStream(fm *FileRangeManager) error {
	// Not implemented yet
	stream, err := a.client.RangeFile(fm.ctx)
	if err != nil {
		return err
	}
	fm.stream = stream
	return nil
}
