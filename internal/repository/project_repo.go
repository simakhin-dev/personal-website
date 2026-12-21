package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/simakhin-dev/personal-website/internal/db/generated"
)

type ProjectRepository struct {
	queries *generated.Queries
}

func NewProjectRepository(queries *generated.Queries) *ProjectRepository {
	return &ProjectRepository{queries}
}

func (r *ProjectRepository) CreateProject(ctx context.Context, arg generated.CreateProjectParams) (generated.Project, error) {
	project, err := r.queries.CreateProject(ctx, arg)
	if err != nil {
		return generated.Project{}, fmt.Errorf("failed to create project: %w", err)
	}
	return project, nil
}

func (r *ProjectRepository) GetProjects(ctx context.Context) ([]generated.Project, error) {
	projects, err := r.queries.GetProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}
	return projects, nil
}

func (r *ProjectRepository) GetProjectByID(ctx context.Context, id pgtype.UUID) (generated.Project, error) {
	project, err := r.queries.GetProjectByID(ctx, id)
	if err != nil {
		return generated.Project{}, fmt.Errorf("failed to get project: %w", err)
	}
	return project, nil
}

func (r *ProjectRepository) DeleteProjectByID(ctx context.Context, id pgtype.UUID) error {
	err := r.queries.DeleteProject(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}
	return nil
}
