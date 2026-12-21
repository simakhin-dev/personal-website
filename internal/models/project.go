package models

type Project struct {
	Title        string         `json:"title"`
	Description  string         `json:"description"`
	Stack        []string       `json:"stack"`
	MainImageURL string         `json:"main_image_url"`
	Images       []ProjectImage `json:"images,omitempty"`
	URL          string         `json:"url,omitempty"`
	SourceURL    string         `json:"source_url,omitempty"`
	IsFeatured   bool           `json:"is_featured"`
	IsPersonal   bool           `json:"is_personal"`
	SortOrder    int            `json:"sort_order"`
	BaseModel
}

type ProjectImage struct {
	ProjectID string `json:"project_id"`
	URL       string `json:"url"`
	Alt       string `json:"alt"`
	SortOrder int    `json:"sort_order"`
	BaseModel
}
