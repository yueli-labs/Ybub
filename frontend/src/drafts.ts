import { ProjectStatus, ServerStatus, type Project, type Server } from '@models'
import { randomID } from '@/utils'

export function createProjectDraft(initial: Project | null = null): Project {
  const draft: Project = {
    id: randomID(),
    serverId: '',
    name: '',
    path: '',
    inspectOnly: false,
    syncLocal: '',
    syncRemote: '',
    recoveryKey: '',
    databaseBackup: undefined,
    dataPath: '',
    lastBackup: undefined,
    nextBackup: undefined,
    lastBackupError: '',
    status: ProjectStatus.ProjectStatusStopped,
    enableBackup: false,
    schedule: '0 2 * * *',
    backupStatus: ProjectStatus.ProjectBackupStatusStopped,
  }
  return initial ? Object.assign(draft, initial) : draft
}

export function createServerDraft(initial: Server | null = null): Server {
  const draft: Server = {
    id: randomID(),
    name: '',
    host: '',
    port: 22,
    username: '',
    password: '',
    identityFile: '',
    lastConnected: undefined,
    status: ServerStatus.ServerStatusDisconnected,
  }
  return initial ? Object.assign(draft, initial) : draft
}
