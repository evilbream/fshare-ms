package grpc

import (
	"fileserver/internal/adapters/grpc/converter"
	"fileserver/internal/application/core/domain"
	"log"

	"github.com/evilbream/proto/golang/fs"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func readClientData(stream fs.FileServer_RangeFileServer, getFileChan chan domain.GetFileRangeRequest) error {
	for {
		req, err := stream.Recv()
		if err != nil {
			return status.Errorf(codes.Internal, "StreamFile: failed to receive file request: %v", err)
		}
		if req == nil {
			return status.Errorf(codes.InvalidArgument, "StreamFile: received nil request")
		}

	senderLoop:
		for {
			select {
			case getFileChan <- converter.GetRangeRequestToDomain(req):
				break senderLoop
			case <-stream.Context().Done():
				log.Println("[INFO] StreamFile: client cancelled the request")
				close(getFileChan)
				return stream.Context().Err()
			}
		}
	}
}

func sendDataToClient(stream fs.FileServer_RangeFileServer, sendFileChan chan domain.GetFileRangeResponse) error {
	for {
		select {
		case response := <-sendFileChan:
			if err := stream.Send(converter.GetRangeResponseToProto(&response)); err != nil {
				return status.Errorf(codes.Internal, "StreamFile: failed to send file chunk: %v", err)
			}
		case <-stream.Context().Done():
			return stream.Context().Err()
		}
	}
}
