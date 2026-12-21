package models

type ProjectImage struct {
	ProjectID string `json:"project_id"`
	URL       string `json:"url"`
	Alt       string `json:"alt"`
	SortOrder int    `json:"sort_order"`
	BaseModel
}
