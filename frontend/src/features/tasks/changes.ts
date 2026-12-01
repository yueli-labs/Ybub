import type { Task, TaskChanges } from '@models'

// The backend owns order, retention and complete bounded output buffers.
export function applyTaskChanges(current: Task[], delta: TaskChanges): Task[] {
  const records = new Map(current.map((task) => [task.id, task]))
  for (const task of delta.changed) records.set(task.id, task)
  return delta.ids.map((id) => records.get(id)!).reverse()
}
