package db

import (
	"fmt"
	"webservice/internal/application/core/domain"

	"gorm.io/gorm"
)

// todo  add caching to not request data from db every time

type Server struct {
	gorm.Model
	HostName string `gorm:"uniqueIndex:idx_host_port"`
	Port     int    `gorm:"uniqueIndex:idx_host_port"`
	Name     string
	Status   domain.ServerStatus `gorm:"default:'offline'"`
}

func (s *Server) toDomain() domain.Server {
	return domain.Server{
		ID:       float64(s.ID),
		HostName: s.HostName,
		Port:     s.Port,
		Name:     s.Name,
		Status:   s.Status,
	}
}

func fromDomain(d domain.Server) Server {
	return Server{
		Model:    gorm.Model{ID: uint(d.ID)},
		Name:     d.Name,
		HostName: d.HostName,
		Port:     d.Port,
		Status:   d.Status,
	}
}

func (a *Adapter) Save(d *domain.Server) (domain.Server, error) {
	dbServer := fromDomain(*d)
	if dbServer.ID == 0 {
		dbServer := a.db.Create(&dbServer)
		if err := dbServer.Error; err != nil {
			return *d, fmt.Errorf("failed to save server: %w", err)
		}
	} else {
		dbServer := a.db.Save(&dbServer)
		if err := dbServer.Error; err != nil {
			return *d, fmt.Errorf("failed to update server: %w", err)
		}
	}
	d.ID = float64(dbServer.ID) // Ensure ID is set after creation
	return *d, nil
}

func (a *Adapter) Get(id uint64) (domain.Server, error) { // change hostanme to server id
	var server Server
	if err := a.db.Where("id = ?", id).First(&server).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return domain.Server{}, fmt.Errorf("server with id - '%d' not found", id)
		}
		return domain.Server{}, fmt.Errorf("failed to get server: %w", err)
	}
	return server.toDomain(), nil

}

func (a *Adapter) List() ([]domain.Server, error) {
	var servers []Server
	if err := a.db.Find(&servers).Error; err != nil {
		return nil, fmt.Errorf("failed to list servers: %w", err)
	}
	domainServers := make([]domain.Server, len(servers))
	for i, server := range servers {
		domainServers[i] = server.toDomain()
	}
	return domainServers, nil
}

func (a *Adapter) Delete(id uint64) error {
	if err := a.db.Where("id = ?", id).Delete(&Server{}).Error; err != nil {
		return fmt.Errorf("failed to delete server: %w", err)
	}
	return nil
}
