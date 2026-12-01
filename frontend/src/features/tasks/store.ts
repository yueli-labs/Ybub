import type { Task, Observation } from '@models'
import { applyTaskChanges } from './changes'
import { desktop, Events } from '@/desktop'

export function activeTask(task: Task) {
  return task.state === 'running' || task.state === 'cancelling'
}
export function taskStatus(state: string) {
  const labels: Record<string, string> = {
    running: '执行中',
    cancelling: '正在取消',
    success: '已完成',
    failed: '失败',
    cancelled: '已取消',
    timeout: '已超时',
    interrupted: '中断待核实',
  }
  return labels[state] ?? state
}
export const useTasks = defineStore('tasks', () => {
  const items = shallowRef<Task[]>([])
  const observations = shallowRef<Partial<Record<string, Observation>>>({})
  const selected = ref('')
  const error = ref('')
  const toast = useToast()
  const projects = useProjectStore()
  let revision = 0
  let pending: Promise<void> | undefined
  let dirty = false

  async function readChanges() {
    do {
      dirty = false
      const delta = await desktop.TaskChanges(revision)
      const records = new Map(items.value.map((task) => [task.id, task]))
      let backupsChanged = false
      for (const task of delta.changed) {
        const previous = records.get(task.id)
        if (
          ['backup', 'restore'].includes(task.kind) &&
          !activeTask(task) &&
          previous?.state !== task.state
        ) {
          backupsChanged = true
          if (revision || previous)
            toast.add({
              title: task.target + ' · ' + taskStatus(task.state),
              description: task.error || task.title,
              color: task.state === 'success' ? 'success' : 'warning',
            })
        }
      }
      items.value = applyTaskChanges(items.value, delta)
      observations.value = delta.observations
      revision = delta.revision
      error.value = delta.journalError ?? ''
      if (backupsChanged) await projects.refresh()
    } while (dirty)
  }
  function refresh() {
    dirty = true
    if (!pending)
      pending = readChanges()
        .catch((cause) => {
          error.value = String(cause)
        })
        .finally(() => {
          pending = undefined
          if (dirty) void refresh()
        })
    return pending
  }
  const unsubscribe = Events.On('tasks:changed', () => {
    void refresh()
  })
  useEventListener(window, 'focus', refresh)
  onScopeDispose(unsubscribe)
  async function start(request: PromiseLike<string>) {
    try {
      const id = await request
      selected.value = id
      await refresh()
      return id
    } catch (cause) {
      toast.add({ title: '任务未能启动', description: String(cause), color: 'error' })
      return ''
    }
  }
  async function cancel(id: string) {
    try {
      await desktop.CancelTask(id)
      await refresh()
    } catch (cause) {
      toast.add({ title: '取消任务失败', description: String(cause), color: 'error' })
    }
  }
  return { items, observations, selected, error, refresh, start, cancel }
})
