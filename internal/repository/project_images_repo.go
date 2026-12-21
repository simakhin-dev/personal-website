package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/simakhin-dev/personal-website/internal/db/generated"
)

type ProjectImagesRepository struct {
	queries *generated.Queries
}

func NewProjectImagesRepository(queries *generated.Queries) *ProjectImagesRepository {
	return &ProjectImagesRepository{queries}
}

func (r *ProjectImagesRepository) CreateProjectImage(ctx context.Context, arg generated.CreateProjectImageParams) (generated.ProjectImage, error) {
	image, err := r.queries.CreateProjectImage(ctx, arg)
	if err != nil {
		return generated.ProjectImage{}, fmt.Errorf("failed to create project image: %w", err)
	}
	return image, nil
}

func (r *ProjectImagesRepository) GetProjectImages(ctx context.Context, projectID pgtype.UUID) ([]generated.ProjectImage, error) {
	images, err := r.queries.GetProjectImages(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project images: %w", err)
	}
	return images, nil
}

func (r *ProjectImagesRepository) GetProjectImageByID(ctx context.Context, id pgtype.UUID) (generated.ProjectImage, error) {
	image, err := r.queries.GetProjectImage(ctx, id)
	if err != nil {
		return generated.ProjectImage{}, fmt.Errorf("failed to get project image: %w", err)
	}
	return image, nil
}

func (r *ProjectImagesRepository) DeleteProjectImageByID(ctx context.Context, id pgtype.UUID) error {
	err := r.queries.DeleteProjectImage(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete project image: %w", err)
	}
	return nil
}
