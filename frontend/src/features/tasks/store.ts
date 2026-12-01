import { failureText, recoveryAdvice } from '@/failure'
import { serviceLabel, tr } from '@/i18n'
import type { Task, Observation } from '@models'
import { applyTaskChanges } from './changes'
import { desktop, Events } from '@/desktop'

export function activeTask(task: Task) {
  return task.state === 'running' || task.state === 'cancelling'
}
export function taskTitle(task: Task) {
  if (task.kind === 'ssh' && !task.archived) return task.title
  if (task.kind === 'restore' && task.title.startsWith('恢复数据库 '))
    return tr('恢复数据库 {name}', { name: task.title.slice('恢复数据库 '.length) })
  return serviceLabel(task.title)
}
export function taskStatus(state: string) {
  const labels: Record<string, string> = {
    running: tr('执行中'),
    cancelling: tr('正在取消'),
    success: tr('已完成'),
    failed: tr('失败'),
    cancelled: tr('已取消'),
    timeout: tr('已超时'),
    interrupted: tr('中断待核实'),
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
              description: task.recovery
                ? recoveryAdvice(task.recovery)
                : task.error || taskTitle(task),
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
          error.value = failureText(cause)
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
      toast.add({ title: tr('任务未能启动'), description: failureText(cause), color: 'error' })
      return ''
    }
  }
  async function cancel(id: string) {
    try {
      await desktop.CancelTask(id)
      await refresh()
    } catch (cause) {
      toast.add({ title: tr('取消任务失败'), description: failureText(cause), color: 'error' })
    }
  }
  return { items, observations, selected, error, refresh, start, cancel }
})
