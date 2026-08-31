import type { MaybeRefOrGetter } from 'vue'
import { toValue } from 'vue'
import { useEventListener } from '@vueuse/core'

export function useTerminalShortcut(
  isExecuting: MaybeRefOrGetter<boolean>,
  stop: () => void | Promise<void>,
) {
  return useEventListener(document, 'keydown', (event: KeyboardEvent) => {
    if (!event.ctrlKey || event.key.toLowerCase() !== 'c' || !toValue(isExecuting)) return
    event.preventDefault()
    void stop()
  })
}
