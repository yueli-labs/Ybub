import { describe, expect, it } from 'vitest'
import { createMutationQueue } from '@/stores/mutationQueue'

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason: unknown) => void
  const promise = new Promise<T>((yes, no) => {
    resolve = yes
    reject = no
  })
  return { promise, resolve, reject }
}

describe('project mutation queue', () => {
  it('does not let a late refresh overtake an active save', async () => {
    const queue = createMutationQueue()
    const saveGate = deferred<void>()
    const events: string[] = []
    const save = queue.run(async () => {
      events.push('save:start')
      await saveGate.promise
      events.push('save:end')
    })
    const refresh = queue.run(async () => {
      events.push('refresh')
    })

    await Promise.resolve()
    expect(events).toEqual(['save:start'])
    saveGate.resolve()
    await Promise.all([save, refresh])
    expect(events).toEqual(['save:start', 'save:end', 'refresh'])
  })

  it('continues after a failed mutation', async () => {
    const queue = createMutationQueue()
    await expect(
      queue.run(async () => {
        throw new Error('disk full')
      }),
    ).rejects.toThrow('disk full')
    await expect(queue.run(async () => 'reloaded')).resolves.toBe('reloaded')
  })
})
