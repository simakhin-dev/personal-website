package service

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/simakhin-dev/personal-website/internal/db/generated"
	"github.com/simakhin-dev/personal-website/internal/models"
	"github.com/simakhin-dev/personal-website/internal/models/mapper"
	"github.com/simakhin-dev/personal-website/internal/repository"
)

type ProjectImageService struct {
	repo *repository.ProjectImagesRepository
}

type CreateProjectImageDTO struct {
	ProjectID pgtype.UUID
	URL       string
	Alt       string
	SortOrder int
}

func NewProjectImageService(repo *repository.ProjectImagesRepository) *ProjectImageService {
	return &ProjectImageService{
		repo: repo,
	}
}

func (s *ProjectImageService) Create(ctx context.Context, dto CreateProjectImageDTO) (models.ProjectImage, error) {
	image, err := s.repo.CreateProjectImage(ctx, generated.CreateProjectImageParams{
		ProjectID: dto.ProjectID,
		Url:       dto.URL,
		Alt:       dto.Alt,
		SortOrder: int32(dto.SortOrder),
	})
	if err != nil {
		return models.ProjectImage{}, fmt.Errorf("failed to create project image: %w", err)
	}
	return mapper.ProjectImageFromDB(image), nil
}

func (s *ProjectImageService) GetAll(ctx context.Context, projectID pgtype.UUID) ([]models.ProjectImage, error) {
	images, err := s.repo.GetProjectImages(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to get project images: %w", err)
	}

	result := make([]models.ProjectImage, 0, len(images))
	for _, image := range images {
		result = append(result, mapper.ProjectImageFromDB(image))
	}
	return result, nil
}

func (s *ProjectImageService) GetByID(ctx context.Context, id pgtype.UUID) (models.ProjectImage, error) {
	image, err := s.repo.GetProjectImageByID(ctx, id)
	if err != nil {
		return models.ProjectImage{}, fmt.Errorf("failed to get project image: %w", err)
	}
	return mapper.ProjectImageFromDB(image), nil
}

func (s *ProjectImageService) DeleteByID(ctx context.Context, id pgtype.UUID) error {
	err := s.repo.DeleteProjectImageByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete project image: %w", err)
	}
	return nil
}
