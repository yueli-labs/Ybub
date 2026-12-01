import type { Project } from '@models'
import { ProjectStatus } from '@models'
import { desktop } from '@/desktop'
import { activeTask, useTasks } from '@/features/tasks/store'

export const useBackupStore = defineStore('backup', () => {
  const tasks = useTasks()
  const projects = useProjectStore()
  const active = computed(() =>
    Object.fromEntries(
      tasks.items
        .filter((t) => t.kind === 'backup' && activeTask(t))
        .map((t) => [t.projectId, true]),
    ),
  )
  const runBackupNow = (project: Project) => tasks.start(desktop.StartBackup(project.id))
  const toggleBackupStatus = (project: Project) =>
    projects.updateProject(project.id, {
      backupStatus:
        project.backupStatus === 'running'
          ? ProjectStatus.ProjectBackupStatusStopped
          : ProjectStatus.ProjectBackupStatusRunning,
    })
  return { active, runBackupNow, toggleBackupStatus }
})
