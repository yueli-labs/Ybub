import type { TerminalLog } from '@/types'
import { appendOutput } from '@/output'
import { SSHService } from '@services/server'
import { useServerStore } from './serverStore'
import { Events } from '@wailsio/runtime'
import { Event, SshCommandOutput } from '@models'

export const useTerminalStore = defineStore('terminal', () => {
  const toast = useToast()
  const serverStore = useServerStore()

  // 状态
  const terminalLogs = ref<TerminalLog[]>([])
  const currentCommand = ref('')
  const commandId = ref('')

  // 计算属性
  const isExecuting = computed(() => terminalLogs.value.some((log) => log.isExecuting))

  // 初始化 - 监听 SSH 输出事件
  let initialized = false
  const init = () => {
    if (initialized) return
    initialized = true
    Events.On(Event.EventSshOutput, (event: { data: SshCommandOutput[] }) => {
      const message = event.data[0]
      const log = terminalLogs.value.find((item) => item.commandId === message.commandId)
      if (log) appendOutput(log.outputs, message.line)
    })
    Events.On(Event.EventSshComplete, (event: { data: SshCommandOutput[] }) => {
      const log = terminalLogs.value.find((item) => item.commandId === event.data[0].commandId)
      if (log) log.isExecuting = false
    })
  }

  // 执行命令
  const executeCommand = async () => {
    if (!currentCommand.value.trim() || serverStore.currentServer?.status !== 'connected') return
    if (isExecuting.value) return
    const commandToExecute = currentCommand.value
    const d = new Date()
    const timestamp = d.toLocaleTimeString()
    const id = d.getTime().toString()

    commandId.value = id
    if (terminalLogs.value.length >= 50)
      terminalLogs.value.splice(0, terminalLogs.value.length - 49)

    terminalLogs.value.push({
      commandId: id,
      timestamp,
      command: currentCommand.value,
      outputs: [],
      isExecuting: true,
    })

    // 清空输入
    currentCommand.value = ''

    try {
      await SSHService.ExecCommandByServerID(serverStore.currentServerId, id, commandToExecute)
    } catch (error: any) {
      const log = terminalLogs.value.find((log) => log.commandId === id)
      if (log) {
        log.isExecuting = false
        appendOutput(log.outputs, String(error))
      }
      toast.add({ color: 'error', title: String(error) })
    } finally {
      const log = terminalLogs.value.find((item) => item.commandId === id)
      if (log) log.isExecuting = false
    }
  }

  const stopCommand = async () => {
    try {
      await SSHService.StopCommand(commandId.value)
      // Keep the UI busy until the backend has actually closed the operation.
    } catch (error: any) {
      toast.add({ color: 'error', title: String(error) })
    }
  }

  // 清空终端
  const clearTerminal = () => {
    if (!isExecuting.value) terminalLogs.value = []
  }

  // 设置当前命令
  const setCurrentCommand = (command: string) => {
    currentCommand.value = command
  }

  return {
    // 状态
    terminalLogs,
    currentCommand,

    // 计算属性
    isExecuting,

    // 方法
    init,
    executeCommand,
    clearTerminal,
    setCurrentCommand,
    stopCommand,
  }
})
