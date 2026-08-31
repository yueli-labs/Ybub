import { effectScope, ref } from 'vue'
import { describe, expect, it, vi } from 'vitest'
import { useTerminalShortcut } from '@/composables/useTerminalShortcut'

describe('terminal shortcut', () => {
  it('cancels from document focus and removes the listener with its Vue scope', () => {
    const executing = ref(true)
    const stop = vi.fn()
    const scope = effectScope()
    scope.run(() => useTerminalShortcut(executing, stop))

    const first = new KeyboardEvent('keydown', { key: 'c', ctrlKey: true, cancelable: true })
    document.dispatchEvent(first)
    expect(stop).toHaveBeenCalledTimes(1)
    expect(first.defaultPrevented).toBe(true)

    scope.stop()
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'c', ctrlKey: true }))
    expect(stop).toHaveBeenCalledTimes(1)
  })
})
