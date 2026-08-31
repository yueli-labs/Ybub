export interface MutationQueue {
  run<T>(operation: () => Promise<T>): Promise<T>
}

export function createMutationQueue(): MutationQueue {
  let pending: Promise<unknown> = Promise.resolve()
  return {
    run<T>(operation: () => Promise<T>): Promise<T> {
      const result = pending.then(operation)
      pending = result.catch(() => undefined)
      return result
    },
  }
}
