import { describe, expect, it } from 'vitest'
import type { Task, TaskChanges } from '@models'
import { applyTaskChanges } from '@/features/tasks/changes'

describe('task output from the desktop bridge', () => {
  const task = (id: string, output: string[], state = 'running') => ({ id, output, state }) as Task
  const delta = (ids: string[], changed: Task[]): TaskChanges => ({
    ids,
    changed,
    revision: 4,
    observations: {},
  })
  it('replaces a rolled-over output buffer and drops expired runs', () => {
    const current = [task('old', ['expired']), task('a', ['old line', 'recent line'])]
    const rows = applyTaskChanges(current, delta(['a'], [task('a', ['recent line', 'new line'])]))
    expect(rows.map((t) => t.output)).toEqual([['recent line', 'new line']])
  })
  it('keeps concurrent runs separate when the older command completes', () => {
    const current = [task('b', ['still working']), task('a', [])]
    const rows = applyTaskChanges(current, delta(['a', 'b'], [task('a', ['done'], 'success')]))
    expect(rows[0]).toBe(current[0])
    expect(rows[1]?.state).toBe('success')
    expect(rows[1]?.output).toEqual(['done'])
  })
})
