-- +goose Up
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE projects (
	id UUID PRIMARY KEY DEFAULT uuid_generate_v4 (),
	title VARCHAR(255) NOT NULL,
	description TEXT NOT NULL,
	stack TEXT[] NOT NULL DEFAULT '{}',
	main_image_url TEXT NOT NULL,
	url TEXT,
	source_url TEXT,
	is_featured BOOLEAN NOT NULL DEFAULT FALSE,
	is_personal BOOLEAN NOT NULL DEFAULT FALSE,
	sort_order INTEGER NOT NULL DEFAULT 0,
	created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
	updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

CREATE INDEX idx_projects_featured_sort ON projects (is_featured, is_personal, sort_order);

CREATE TABLE project_images (
	id UUID PRIMARY KEY DEFAULT uuid_generate_v4 (),
	project_id UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
	url TEXT NOT NULL,
	alt TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0,
	created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
	updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

CREATE INDEX idx_project_images_project_id ON project_images (project_id);

-- +goose Down
DROP TABLE IF EXISTS project_images;

DROP TABLE IF EXISTS projects;