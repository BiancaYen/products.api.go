package apps

import (
	"context"
	"fmt"
	"time"
)

type App struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Domain    string    `json:"domain"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateAppRequest struct {
	Name   string `json:"name" validate:"required,min=1,max=255"`
	Domain string `json:"domain" validate:"required,min=1,max=255"`
}

type UpdateAppRequest struct {
	Name   string `json:"name" validate:"required,min=1,max=255"`
	Domain string `json:"domain" validate:"required,min=1,max=255"`
}

type Repository interface {
	Create(ctx context.Context, name, domain string) (*App, error)
	GetByID(ctx context.Context, id int) (*App, error)
	GetByDomain(ctx context.Context, domain string) (*App, error)
	List(ctx context.Context) ([]*App, error)
	Update(ctx context.Context, id int, name, domain string) (*App, error)
	Delete(ctx context.Context, id int) error
	Exists(ctx context.Context, id int) (bool, error)
}

type Service interface {
	CreateApp(ctx context.Context, req *CreateAppRequest) (*App, error)
	GetApp(ctx context.Context, id int) (*App, error)
	ListApps(ctx context.Context) ([]*App, error)
	UpdateApp(ctx context.Context, id int, req *UpdateAppRequest) (*App, error)
	DeleteApp(ctx context.Context, id int) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateApp(ctx context.Context, req *CreateAppRequest) (*App, error) {
	// Check if domain already exists
	existingApp, err := s.repo.GetByDomain(ctx, req.Domain)
	if err == nil && existingApp != nil {
		return nil, fmt.Errorf("domain %s already exists", req.Domain)
	}

	app, err := s.repo.Create(ctx, req.Name, req.Domain)
	if err != nil {
		return nil, fmt.Errorf("failed to create app: %w", err)
	}

	return app, nil
}

func (s *service) GetApp(ctx context.Context, id int) (*App, error) {
	app, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get app: %w", err)
	}

	return app, nil
}

func (s *service) ListApps(ctx context.Context) ([]*App, error) {
	apps, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list apps: %w", err)
	}

	return apps, nil
}

func (s *service) UpdateApp(ctx context.Context, id int, req *UpdateAppRequest) (*App, error) {
	// Check if app exists
	exists, err := s.repo.Exists(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to check if app exists: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("app with id %d not found", id)
	}

	// Check if domain already exists for another app
	existingApp, err := s.repo.GetByDomain(ctx, req.Domain)
	if err == nil && existingApp != nil && existingApp.ID != id {
		return nil, fmt.Errorf("domain %s already exists", req.Domain)
	}

	app, err := s.repo.Update(ctx, id, req.Name, req.Domain)
	if err != nil {
		return nil, fmt.Errorf("failed to update app: %w", err)
	}

	return app, nil
}

func (s *service) DeleteApp(ctx context.Context, id int) error {
	// Check if app exists
	exists, err := s.repo.Exists(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to check if app exists: %w", err)
	}
	if !exists {
		return fmt.Errorf("app with id %d not found", id)
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete app: %w", err)
	}

	return nil
}
