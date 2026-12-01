import { failureText } from '@/failure'
import { tr } from '@/i18n'
import { desktop } from '@/desktop'
import { Server, type Project, ProjectStatus, ServerStatus } from '@models'

export const useCenterStore = defineStore('centerStore', () => {
  const toast = useToast()
  const serverStore = useServerStore()
  const projectStore = useProjectStore()

  const { servers } = storeToRefs(serverStore)

  // 添加服务器
  const createServer = async (server: Omit<Server, 'status'>) => {
    const newServer: Server = {
      ...server,
      port: Number(server.port) || 22,
      status: ServerStatus.ServerStatusDisconnected,
    }

    try {
      await desktop.CreateServer(newServer)
      servers.value.push({ ...newServer, password: undefined })
      serverStore.currentServerId = server.id
      void serverStore.connectServer(server.id).catch(() => {
        /* Saved config remains editable when offline. */
      })

      return { ...newServer, password: undefined }
    } catch (error) {
      toast.add({ color: 'error', title: tr('添加服务器失败'), description: failureText(error) })
      throw error
    }
  }

  // 添加项目
  const createProject = async (project: Omit<Project, 'status'>) => {
    const newProject: Project = {
      ...project,
      serverId: serverStore.currentServerId,
      status: ProjectStatus.ProjectBackupStatusStopped,
    }

    try {
      await projectStore.createProject(newProject)

      toast.add({
        color: 'success',
        title: String(tr('项目 {name} 已添加', { name: newProject.name })),
      })
      return newProject
    } catch (error) {
      toast.add({ color: 'error', title: tr('添加项目失败'), description: failureText(error) })
      throw error
    }
  }

  // 删除服务器
  const removeServer = async (id: string) => {
    try {
      await projectStore.removeServer(id)
      serverStore.forgetServer(id)

      toast.add({ color: 'success', title: String(tr('服务器已删除')) })
    } catch (error) {
      toast.add({ color: 'error', title: tr('删除服务器失败'), description: failureText(error) })
      throw error
    }
  }

  // 删除项目
  const removeProject = async (id: string) => {
    try {
      await projectStore.removeProject(id)

      toast.add({ color: 'success', title: String(tr('项目已删除')) })
    } catch (error) {
      toast.add({ color: 'error', title: tr('删除项目失败'), description: failureText(error) })
      throw error
    }
  }

  return { createServer, createProject, removeServer, removeProject }
})
