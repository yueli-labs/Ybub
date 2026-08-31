import { ProjectStatus, type Project, type BackupOutput, Event } from '@models'
import { ServerCenter } from '@services/service_center'
import { Events } from '@wailsio/runtime'

export const useBackupStore = defineStore('backup', () => {
  const toast = useToast()
  const projects = useProjectStore()
  const active = ref<Record<string, boolean>>({})
  const manual = new Set<string>()
  const recentManualFailures = new Map<string, number>()
  let initialized = false
  const init = () => {
    if (initialized) return
    initialized = true
    Events.On(Event.EventBackupProgress, async (event: { data: BackupOutput[] }) => {
      const message = event.data[0]
      if (message.status === 'started') active.value[message.projectId] = true
      if (message.status === 'failed') {
        delete active.value[message.projectId]
        const recentlyReported =
          Date.now() - (recentManualFailures.get(message.projectId) ?? 0) < 5_000
        if (!manual.has(message.projectId) && !recentlyReported)
          toast.add({ title: '备份失败', description: message.message, color: 'error' })
        await projects.refresh().catch(() => {})
      }
    })
    Events.On(Event.EventBackupComplete, async (event: { data: BackupOutput[] }) => {
      const message = event.data[0]
      delete active.value[message.projectId]
      try {
        await projects.refresh()
      } catch (error) {
        toast.add({ title: '读取备份状态失败', description: String(error), color: 'error' })
      }
      const project = projects.getProjectById(message.projectId)
      toast.add({ title: `项目 ${project?.name ?? message.projectId} 备份完成`, color: 'success' })
    })
  }
  const runBackupNow = async (project: Project) => {
    if (active.value[project.id]) return
    active.value[project.id] = true
    manual.add(project.id)
    recentManualFailures.delete(project.id)
    try {
      await ServerCenter.BackupProjectManually(project)
      await projects.refresh()
    } catch (error) {
      recentManualFailures.set(project.id, Date.now())
      toast.add({ title: '备份失败', description: String(error), color: 'error' })
      throw error
    } finally {
      delete active.value[project.id]
      manual.delete(project.id)
    }
  }
  const toggleBackupStatus = async (project: Project) => {
    await projects.updateProject(project.id, {
      backupStatus:
        project.backupStatus === ProjectStatus.ProjectBackupStatusRunning
          ? ProjectStatus.ProjectBackupStatusStopped
          : ProjectStatus.ProjectBackupStatusRunning,
    })
  }
  return { init, active, runBackupNow, toggleBackupStatus }
})
