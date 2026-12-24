package services

import (
	"context"
	"fmt"
	"time"

	"install-platform/internal/database"
	"install-platform/internal/models"
)

// ServerService handles server operations
type ServerService struct {
	mongoDB *database.MongoDB
}

// NewServerService creates a new server service
func NewServerService(mongoDB *database.MongoDB) *ServerService {
	return &ServerService{
		mongoDB: mongoDB,
	}
}

// AddServer adds a new server
func (s *ServerService) AddServer(server *models.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.InsertServer(ctx, server)
}

// GetServers returns all servers
func (s *ServerService) GetServers() ([]models.Server, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.FindServers(ctx)
}

// GetServer returns a server by ID
func (s *ServerService) GetServer(id string) (*models.Server, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.FindServerByID(ctx, id)
}

// UpdateServer updates a server
func (s *ServerService) UpdateServer(id string, update map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.UpdateServer(ctx, id, update)
}

// DeleteServer deletes a server
func (s *ServerService) DeleteServer(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.DeleteServer(ctx, id)
}

// ValidateServer validates server data
func (s *ServerService) ValidateServer(server *models.Server) error {
	if server.Name == "" {
		return fmt.Errorf("server name is required")
	}
	if server.Host == "" {
		return fmt.Errorf("server host is required")
	}
	if server.Port == 0 {
		server.Port = 22
	}
	if server.User == "" {
		return fmt.Errorf("server user is required")
	}
	if server.KeyPath == "" && server.Password == "" {
		return fmt.Errorf("either key_path or password must be provided")
	}
	return nil
}