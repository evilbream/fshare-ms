package filedb

import (
	"fmt"
	"path/filepath"
	"shared/system"
	"webservice/internal/application/core/domain"
	"webservice/pkg/storage"
)

type ServerRepository struct {
	fileStorage *storage.FileStorage[domain.Server]
}

func NewServerRepository() (*ServerRepository, error) {
	// when userrepo appears we need to move this code to separate service
	storageFolder := system.GetEnvValueWithDefault("STORAGE_PATH", "./data")
	storageFolder, err := filepath.Abs(storageFolder)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for storage folder: %w", err)
	}
	fPath := filepath.Join(storageFolder, "servers.json")
	fs, err := storage.NewFileStorage[domain.Server](fPath)
	if err != nil {
		return nil, err
	}
	return &ServerRepository{fileStorage: fs}, nil
}

func (s *ServerRepository) Get(id uint64) (domain.Server, bool) {
	return s.fileStorage.Get(id)
}
func (s *ServerRepository) Save(server domain.Server) (domain.Server, error) {
	if server.ID != 0 {
		if err := s.fileStorage.Update(server, server.ID); err != nil {
			return server, fmt.Errorf("failed to save server: %w", err)
		}
		return server, nil
	}
	serverID, err := s.fileStorage.Save(server)
	if err != nil {
		return server, fmt.Errorf("failed to save server: %w", err)
	}
	server.ID = serverID
	return server, nil

}
func (s *ServerRepository) List() ([]domain.Server, error) {
	return s.fileStorage.List(), nil
}
func (s *ServerRepository) Delete(id uint64) error {
	return s.fileStorage.Delete(id)
}
