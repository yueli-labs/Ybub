import { ProjectStatus, SshCommandOutput } from '@models'
import { SSHService } from '@services/server'
import { useProjectStore } from './projectStore'
import type { DockerOutput } from '@/types'
import { appendOutput, settleCommand } from '@/output'
import { Event } from '@models'

import { Events } from '@wailsio/runtime'

export const useDockerStore = defineStore('docker', () => {
  const toast = useToast()
  const projectStore = useProjectStore()

  // 状态
  const commandOutput = ref<DockerOutput>({
    command: '',
    status: '',
    outputs: [],
    commandId: '',
  })
  const showCommandOutput = ref(false)

  let initialized = false
  const init = () => {
    if (initialized) return
    initialized = true
    Events.On(Event.EventSshOutput, (event: { data: any[] }) => {
      const message: SshCommandOutput = event.data[0]

      if (message.commandId !== commandOutput.value.commandId) {
        return
      }
      appendOutput(commandOutput.value.outputs, message.line)
    })

    Events.On(Event.EventSshComplete, (event: { data: any[] }) => {
      const { commandId } = event.data[0] as SshCommandOutput
      settleCommand(commandOutput.value, commandId, 'finish')
    })
  }

  // 执行命令并显示输出
  const runCommandAndShowOutput = async (projectId: string, command: string) => {
    const project = projectStore.getProjectById(projectId)
    if (!project) return

    const quotedPath = "'" + project.path.replace(/'/g, "'\\''") + "'"
    const commands = `cd ${quotedPath} && ${command}`
    const commandId = randomID()

    commandOutput.value = {
      commandId,
      command: commands,
      status: 'working',
      outputs: [],
    }
    showCommandOutput.value = true

    try {
      await SSHService.ExecProjectCommand(project, commandId, [command])
      settleCommand(commandOutput.value, commandId, 'finish')
    } catch (err: any) {
      settleCommand(commandOutput.value, commandId, 'error')
      throw err
    }
  }

  // 统一的 Docker 命令执行封装
  const executeDockerCommand = async (
    projectId: string,
    command: string,
    successStatus: ProjectStatus | null,
    successMessage: string,
    errorMessage: string,
  ) => {
    try {
      await runCommandAndShowOutput(projectId, command)

      const project = projectStore.getProjectById(projectId)
      if (project) {
        if (successStatus) {
          await projectStore.updateProjectStatus(projectId, successStatus)
        }
      }

      toast.add({ color: 'success', title: String(successMessage) })
    } catch (err: any) {
      console.log(err)
      toast.add({ color: 'error', title: String(`${errorMessage}: ${err.message}`) })

      const project = projectStore.getProjectById(projectId)
      if (project) {
        await projectStore.updateProjectStatus(projectId, ProjectStatus.ProjectStatusError)
      }

      throw err
    }
  }

  // Docker Pull
  const dockerPull = async (projectId: string) => {
    await executeDockerCommand(
      projectId,
      'docker-compose pull',
      null,
      '镜像拉取完成',
      '容器拉取失败',
    )
  }

  // Docker Up
  const dockerUp = async (projectId: string) => {
    await executeDockerCommand(
      projectId,
      'docker-compose up -d',
      ProjectStatus.ProjectStatusRunning,
      '容器启动成功',
      '容器启动失败',
    )
  }

  // Docker Down
  const dockerDown = async (projectId: string) => {
    await executeDockerCommand(
      projectId,
      'docker-compose down',
      ProjectStatus.ProjectStatusStopped,
      '容器停止成功',
      '容器停止失败',
    )
  }

  // Docker Logs (不需要更新状态)
  const dockerLogs = async (projectId: string) => {
    await runCommandAndShowOutput(projectId, 'docker-compose logs --tail=50')
  }

  // 关闭输出对话框
  const closeCommandOutput = () => {
    showCommandOutput.value = false
  }

  return {
    // 状态
    commandOutput,
    showCommandOutput,

    // 方法
    init,
    runCommandAndShowOutput,
    dockerPull,
    dockerUp,
    dockerDown,
    dockerLogs,
    closeCommandOutput,
  }
})
