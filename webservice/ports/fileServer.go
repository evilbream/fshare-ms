package ports

import "context"

type FileServicePort interface {
	Ping(ctx context.Context, serverId uint64) error
}
