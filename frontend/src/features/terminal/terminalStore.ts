import { desktop } from '@/desktop'
import { activeTask, useTasks } from '@/features/tasks/store'

export const useTerminalStore = defineStore('terminal', () => {
  const servers = useServerStore()
  const tasks = useTasks()
  const drafts = reactive<Record<string, string>>({})
  const currentCommand = computed({
    get: () => drafts[servers.currentServerId] ?? '',
    set: (value: string) => {
      if (servers.currentServerId) drafts[servers.currentServerId] = value
    },
  })
  const cleared = ref<Record<string, number>>({})
  const launching = reactive(new Set<string>())
  const visible = computed(() =>
    tasks.items.filter(
      (t) =>
        t.kind === 'ssh' &&
        !t.archived &&
        t.serverId === servers.currentServerId &&
        t.revision > (cleared.value[t.serverId] ?? 0),
    ),
  )
  const terminalTasks = computed(() => visible.value.slice().reverse())
  const isExecuting = computed(
    () => launching.has(servers.currentServerId) || visible.value.some(activeTask),
  )
  async function executeCommand(cols: number, rows: number) {
    const command = currentCommand.value.trim()
    if (!command || isExecuting.value || servers.currentServer?.status !== 'connected') return
    const id = servers.currentServerId
    const draft = currentCommand.value
    launching.add(id)
    try {
      if ((await tasks.start(desktop.RunCommand(id, command, cols, rows))) && drafts[id] === draft)
        delete drafts[id]
    } finally {
      launching.delete(id)
    }
  }
  async function stopCommand() {
    const task = visible.value.find(activeTask)
    if (task) await tasks.cancel(task.id)
  }
  function clearTerminal() {
    if (!isExecuting.value)
      cleared.value[servers.currentServerId] = Math.max(0, ...visible.value.map((t) => t.revision))
  }
  return { terminalTasks, currentCommand, isExecuting, executeCommand, stopCommand, clearTerminal }
})
