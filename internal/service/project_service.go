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

type ProjectService struct {
	repo *repository.ProjectRepository
}

type CreateProjectDTO struct {
	Title        string
	Description  string
	Stack        []string
	MainImageURL string
	URL          string
	SourceURL    string
	IsFeatured   bool
	IsPersonal   bool
	SortOrder    int
}

func NewProjectService(repo *repository.ProjectRepository) *ProjectService {
	return &ProjectService{
		repo: repo,
	}
}

func (s *ProjectService) Create(ctx context.Context, dto CreateProjectDTO) (models.Project, error) {
	project, err := s.repo.CreateProject(ctx, generated.CreateProjectParams{
		Title:        dto.Title,
		Description:  dto.Description,
		Stack:        dto.Stack,
		MainImageUrl: dto.MainImageURL,
		Url:          nullableText(dto.URL),
		SourceUrl:    nullableText(dto.SourceURL),
		IsFeatured:   dto.IsFeatured,
		IsPersonal:   dto.IsPersonal,
		SortOrder:    int32(dto.SortOrder),
	})
	if err != nil {
		return models.Project{}, fmt.Errorf("failed to create project: %w", err)
	}
	return mapper.ProjectFromDB(project), nil
}

func nullableText(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}

	return pgtype.Text{String: value, Valid: true}
}

func (s *ProjectService) GetAll(ctx context.Context) ([]models.Project, error) {
	projects, err := s.repo.GetProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get projects: %w", err)
	}

	result := make([]models.Project, 0, len(projects))
	for _, project := range projects {
		result = append(result, mapper.ProjectFromDB(project))
	}
	return result, nil
}

func (s *ProjectService) GetByID(ctx context.Context, id pgtype.UUID) (models.Project, error) {
	project, err := s.repo.GetProjectByID(ctx, id)
	if err != nil {
		return models.Project{}, fmt.Errorf("failed to get project: %w", err)
	}
	return mapper.ProjectFromDB(project), nil
}

func (s *ProjectService) DeleteByID(ctx context.Context, id pgtype.UUID) error {
	err := s.repo.DeleteProjectByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete project: %w", err)
	}
	return nil
}
