import { failureText } from '@/failure'
import { tr } from '@/i18n'
import { desktop } from '@/desktop'
import type { Project } from '@models'
import { useServerStore } from '@/features/servers/serverStore'
import { createMutationQueue } from '@/stores/mutationQueue'

export const useProjectStore = defineStore('project', () => {
  const toast = useToast()
  const serverStore = useServerStore()
  const projects = ref<Project[]>([])
  // All reads and mutations share one queue: a late refresh cannot overwrite a newer save.
  const mutations = createMutationQueue()
  async function readProjects() {
    projects.value = (await desktop.ListProjects()) ?? []
  }
  const refresh = () => mutations.run(readProjects)
  const getProjectById = (id: string) => projects.value.find((p) => p.id === id)
  const getProjectsByServerId = (id: string) => projects.value.filter((p) => p.serverId === id)
  const currentServerProjects = computed(() => getProjectsByServerId(serverStore.currentServerId))
  const selections = ref<Record<string, string>>({})
  const current = computed(
    () =>
      currentServerProjects.value.find(
        (p) => p.id === selections.value[serverStore.currentServerId],
      ) ?? currentServerProjects.value[0],
  )
  function select(id: string) {
    const project = getProjectById(id)
    if (!project) return
    serverStore.setCurrentServer(project.serverId)
    selections.value[project.serverId] = id
  }
  const updateProject = (id: string, updates: Partial<Project>) =>
    mutations.run(async () => {
      const project = getProjectById(id)
      if (!project) throw new Error(tr('项目不存在'))
      try {
        await desktop.UpdateProject({ ...project, ...updates })
        await readProjects()
        toast.add({
          color: 'success',
          title: tr('项目 {name} 已更新', { name: getProjectById(id)?.name ?? id }),
        })
      } catch (error) {
        toast.add({ color: 'error', title: tr('更新项目失败'), description: failureText(error) })
        throw error
      }
    })
  const createProject = (project: Project) =>
    mutations.run(async () => {
      await desktop.CreateProject(project)
      await readProjects()
      return getProjectById(project.id)
    })
  const removeProject = (id: string) =>
    mutations.run(async () => {
      await desktop.RemoveProject(id)
      await readProjects()
    })
  const removeServer = (id: string) =>
    mutations.run(async () => {
      await desktop.RemoveServer(id)
      await readProjects()
    })
  return {
    projects,
    current,
    select,
    currentServerProjects,
    init: refresh,
    refresh,
    getProjectById,
    getProjectsByServerId,
    updateProject,
    createProject,
    removeProject,
    removeServer,
  }
})
