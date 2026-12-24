import { $api } from '@/lib'
import { ProjectsResponse } from '@/types'

class ProjectService {
	private readonly API_URL: string = "/api/projects"

	public async getAll() {
		const res = await $api.get<ProjectsResponse>(this.API_URL)
		return res.data.data.projects
	}
}

export const projectService = new ProjectService()