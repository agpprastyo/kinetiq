package project

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
)

type Service interface {
	Create(ctx context.Context, ownerUserID, name string) (*Project, error)
	List(ctx context.Context, ownerUserID string) ([]Project, error)
	Get(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, error)
}

type ProjectService struct {
	repo Repository
}

func NewProjectService(repo Repository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) Create(ctx context.Context, ownerUserID, name string) (*Project, error) {
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		return nil, errors.New("project name cannot be empty")
	}
	if len(trimmedName) > 100 {
		return nil, errors.New("project name exceeds maximum length of 100 characters")
	}

	return s.repo.CreateProject(ctx, ownerUserID, trimmedName)
}

func (s *ProjectService) List(ctx context.Context, ownerUserID string) ([]Project, error) {
	return s.repo.ListProjects(ctx, ownerUserID)
}

func (s *ProjectService) Get(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, error) {
	return s.repo.GetProject(ctx, ownerUserID, projectID)
}
