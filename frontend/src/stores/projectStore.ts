import type { Project, ProjectStatus } from '@models'
import { ConfigManager } from '@services/conf'
import { ServerCenter } from '@services/service_center'
import { useServerStore } from './serverStore'
import { createMutationQueue } from './mutationQueue'

export const useProjectStore = defineStore('project', () => {
  const toast = useToast()
  const serverStore = useServerStore()
  const projects = ref<Project[]>([])
  // All reads and mutations share one queue: a late refresh cannot overwrite a newer save.
  const mutations = createMutationQueue()
  async function readProjects() {
    projects.value = (await ConfigManager.ListProjects()) ?? []
  }
  const refresh = () => mutations.run(readProjects)
  const getProjectById = (id: string) => projects.value.find((p) => p.id === id)
  const getProjectsByServerId = (id: string) => projects.value.filter((p) => p.serverId === id)
  const currentServerProjects = computed(() => getProjectsByServerId(serverStore.currentServerId))
  const updateProject = (id: string, updates: Partial<Project>) =>
    mutations.run(async () => {
      const project = getProjectById(id)
      if (!project) throw new Error('项目不存在')
      try {
        await ServerCenter.UpdateProject({ ...project, ...updates })
        await readProjects()
        toast.add({ color: 'success', title: `项目 ${getProjectById(id)?.name ?? id} 已更新` })
      } catch (error) {
        toast.add({ color: 'error', title: '更新项目失败', description: String(error) })
        throw error
      }
    })
  const createProject = (project: Project) =>
    mutations.run(async () => {
      await ServerCenter.CreateProjectWithScheduler(project)
      await readProjects()
      return getProjectById(project.id)
    })
  const removeProject = (id: string) =>
    mutations.run(async () => {
      await ServerCenter.RemoveProject(id)
      await readProjects()
    })
  const removeServer = (id: string) =>
    mutations.run(async () => {
      await ServerCenter.RemoveServer(id)
      await readProjects()
    })
  const updateProjectStatus = (id: string, status: ProjectStatus) => updateProject(id, { status })
  return {
    projects,
    currentServerProjects,
    init: refresh,
    refresh,
    getProjectById,
    getProjectsByServerId,
    updateProject,
    createProject,
    removeProject,
    removeServer,
    updateProjectStatus,
  }
})
