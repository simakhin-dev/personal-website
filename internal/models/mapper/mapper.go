package mapper

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/simakhin-dev/personal-website/internal/db/generated"
	"github.com/simakhin-dev/personal-website/internal/models"
)

func ProjectFromDB(project generated.Project) models.Project {
	return models.Project{
		ID:           uuidValue(project.ID),
		Title:        project.Title,
		Description:  project.Description,
		Stack:        project.Stack,
		MainImageURL: project.MainImageUrl,
		URL:          textValue(project.Url),
		SourceURL:    textValue(project.SourceUrl),
		IsFeatured:   project.IsFeatured,
		IsPersonal:   project.IsPersonal,
		SortOrder:    int(project.SortOrder),
		CreatedAt:    timestampValue(project.CreatedAt),
		UpdatedAt:    timestampValue(project.UpdatedAt),
	}
}

func ProjectImageFromDB(image generated.ProjectImage) models.ProjectImage {
	return models.ProjectImage{
		ID:        uuidValue(image.ID),
		ProjectID: uuidValue(image.ProjectID),
		URL:       image.Url,
		Alt:       image.Alt,
		SortOrder: int(image.SortOrder),
		CreatedAt: timestampValue(image.CreatedAt),
		UpdatedAt: timestampValue(image.UpdatedAt),
	}
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func uuidValue(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	return value.String()
}

func timestampValue(value pgtype.Timestamptz) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time
}
