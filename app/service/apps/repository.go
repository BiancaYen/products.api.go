package apps

import (
	"context"
	"database/sql"
	"fmt"

	sqlc "hyve-apps/app/drivers/db/gen"
)

type repository struct {
	queries *sqlc.Queries
}

func NewRepository(queries *sqlc.Queries) Repository {
	return &repository{queries: queries}
}

func (r *repository) Create(ctx context.Context, name, domain string) (*App, error) {
	result, err := r.queries.CreateApp(ctx, sqlc.CreateAppParams{
		Name:   name,
		Domain: domain,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create app in database: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("failed to get last insert id: %w", err)
	}

	// Get the created app
	app, err := r.GetByID(ctx, int(id))
	if err != nil {
		return nil, fmt.Errorf("failed to get created app: %w", err)
	}

	return app, nil
}

func (r *repository) GetByID(ctx context.Context, id int) (*App, error) {
	dbApp, err := r.queries.GetAppByID(ctx, int32(id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get app by id: %w", err)
	}

	return &App{
		ID:        int(dbApp.ID),
		Name:      dbApp.Name,
		Domain:    dbApp.Domain,
		CreatedAt: dbApp.CreatedAt.Time,
		UpdatedAt: dbApp.UpdatedAt.Time,
	}, nil
}

func (r *repository) GetByDomain(ctx context.Context, domain string) (*App, error) {
	dbApp, err := r.queries.GetAppByDomain(ctx, domain)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get app by domain: %w", err)
	}

	return &App{
		ID:        int(dbApp.ID),
		Name:      dbApp.Name,
		Domain:    dbApp.Domain,
		CreatedAt: dbApp.CreatedAt.Time,
		UpdatedAt: dbApp.UpdatedAt.Time,
	}, nil
}

func (r *repository) List(ctx context.Context) ([]*App, error) {
	dbApps, err := r.queries.ListApps(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list apps: %w", err)
	}

	apps := make([]*App, len(dbApps))
	for i, dbApp := range dbApps {
		apps[i] = &App{
			ID:        int(dbApp.ID),
			Name:      dbApp.Name,
			Domain:    dbApp.Domain,
			CreatedAt: dbApp.CreatedAt.Time,
			UpdatedAt: dbApp.UpdatedAt.Time,
		}
	}

	return apps, nil
}

func (r *repository) Update(ctx context.Context, id int, name, domain string) (*App, error) {
	err := r.queries.UpdateApp(ctx, sqlc.UpdateAppParams{
		ID:     int32(id),
		Name:   name,
		Domain: domain,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update app in database: %w", err)
	}

	// Get the updated app
	app, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get updated app: %w", err)
	}

	return app, nil
}

func (r *repository) Delete(ctx context.Context, id int) error {
	err := r.queries.DeleteApp(ctx, int32(id))
	if err != nil {
		return fmt.Errorf("failed to delete app from database: %w", err)
	}

	return nil
}

func (r *repository) Exists(ctx context.Context, id int) (bool, error) {
	exists, err := r.queries.AppExists(ctx, int32(id))
	if err != nil {
		return false, fmt.Errorf("failed to check if app exists: %w", err)
	}

	return exists, nil
}
