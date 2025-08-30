package service

import (
	"context"
	"errors"
	"webservice/internal/application/core/domain"
	"webservice/ports"
)

type ServerService struct {
	repo ports.ServerRepository
}

func NewServerService(repo ports.ServerRepository) *ServerService {
	return &ServerService{
		repo: repo,
	}
}

func (s ServerService) updateServerStatus(id uint64, newStatus domain.ServerStatus) error {
	server, err := s.repo.Get(id)
	if err != nil {
		return errors.New("server not found: " + err.Error())
	}

	if server.Status == newStatus {
		return nil
	}
	server.Status = newStatus
	_, err = s.repo.Save(&server)
	if err != nil {
		return errors.New("failed to update server status: " + err.Error())
	}
	return nil

}

func (s ServerService) AddServer(ctx context.Context, server domain.Server) (domain.Server, error) {
	if err := s.validateServer(server); err != nil {
		return domain.Server{}, err
	}

	return s.repo.Save(&server)
}

func (s ServerService) GetServer(ctx context.Context, id uint64) (domain.Server, error) {
	return s.repo.Get(id)
}

func (s ServerService) UpdateServer(ctx context.Context, server domain.Server) (domain.Server, error) {
	if _, err := s.repo.Get(uint64(server.ID)); err != nil {
		return domain.Server{}, errors.New("server not found for update: " + err.Error())
	}

	if err := s.validateServer(server); err != nil {
		return domain.Server{}, err
	}

	return s.repo.Save(&server)
}

func (s ServerService) RemoveServer(ctx context.Context, id uint64) error {
	if _, err := s.repo.Get(id); err != nil {
		return errors.New("server not found: " + err.Error())
	}

	return s.repo.Delete(id)
}

func (s ServerService) ListServers(ctx context.Context) ([]domain.Server, error) {
	return s.repo.List()
}

func (s ServerService) validateServer(server domain.Server) error {
	if server.HostName == "" {
		return errors.New("hostname is required")
	}
	if server.Port <= 0 || server.Port > 65535 {
		return errors.New("invalid port number")
	}
	if server.Name == "" {
		return errors.New("server name is required")
	}
	return nil
}
