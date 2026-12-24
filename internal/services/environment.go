package services

import (
	"context"
	"fmt"
	"time"

	"install-platform/internal/database"
	"install-platform/internal/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// EnvironmentService handles environment operations
type EnvironmentService struct {
	mongoDB *database.MongoDB
}

// NewEnvironmentService creates a new environment service
func NewEnvironmentService(mongoDB *database.MongoDB) *EnvironmentService {
	return &EnvironmentService{
		mongoDB: mongoDB,
	}
}

// GetEnvironments returns all environments
func (s *EnvironmentService) GetEnvironments() ([]models.Environment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.FindEnvironments(ctx)
}

// GetEnvironment returns a single environment by ID
func (s *EnvironmentService) GetEnvironment(id string) (*models.Environment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid environment ID: %w", err)
	}

	return s.mongoDB.FindEnvironmentByID(ctx, objectID)
}

// GetEnvironmentByName returns a single environment by name
func (s *EnvironmentService) GetEnvironmentByName(name string) (*models.Environment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.FindEnvironmentByName(ctx, name)
}

// AddEnvironment adds a new environment
func (s *EnvironmentService) AddEnvironment(env *models.Environment) error {
	if err := s.ValidateEnvironment(env); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check if environment with the same name already exists
	existing, _ := s.mongoDB.FindEnvironmentByName(ctx, env.Name)
	if existing != nil {
		return fmt.Errorf("environment with name '%s' already exists", env.Name)
	}

	return s.mongoDB.InsertEnvironment(ctx, env)
}

// UpdateEnvironment updates an existing environment
func (s *EnvironmentService) UpdateEnvironment(id string, updateData map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid environment ID: %w", err)
	}

	updateData["updated_at"] = time.Now()
	return s.mongoDB.UpdateEnvironment(ctx, objectID, updateData)
}

// DeleteEnvironment deletes an environment
func (s *EnvironmentService) DeleteEnvironment(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid environment ID: %w", err)
	}

	return s.mongoDB.DeleteEnvironment(ctx, objectID)
}

// ValidateEnvironment validates environment data
func (s *EnvironmentService) ValidateEnvironment(env *models.Environment) error {
	if env.Name == "" {
		return fmt.Errorf("environment name is required")
	}
	if env.MinioURL == "" {
		return fmt.Errorf("MinIO URL is required")
	}
	if env.AccessKey == "" {
		return fmt.Errorf("access key is required")
	}
	if env.SecretKey == "" {
		return fmt.Errorf("secret key is required")
	}
	if env.Bucket == "" {
		return fmt.Errorf("bucket is required")
	}
	if env.Region == "" {
		env.Region = "us-east-1" // default region
	}
	if env.ArchiveName == "" {
		env.ArchiveName = "local-edr_linux_amd64.tar.gz" // default archive name
	}
	return nil
}
