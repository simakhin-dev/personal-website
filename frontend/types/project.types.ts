import { Response } from './base.types'
import { ProjectImage } from './project-image.types'

export interface Project {
	id: string
	title: string
  description: string
  stack: string[]
  main_image_url: string
  images?: ProjectImage[]
  url?: string
  source_url?: string
  is_featured: boolean
  is_personal: boolean
  sort_order: number
  created_at: string
  updated_at: string
}

export interface ProjectsData {
  projects: Project[]
}
export type ProjectsResponse = Response<ProjectsData>