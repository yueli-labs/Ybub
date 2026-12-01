<script setup lang="ts">
import { failureText, recoveryAdvice } from '@/failure'
import { locale, tr } from '@/i18n'

import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import type { Task } from '@models'
import { desktop } from '@/desktop'
import { activeTask } from '@/features/tasks/store'

const props = defineProps<{ tasks: Task[]; interactive?: boolean; autoScroll?: boolean }>()
const emit = defineEmits<{ resize: [cols: number, rows: number]; idleClick: [] }>()
const host = useTemplateRef<HTMLDivElement>('host')
const active = computed(() => props.interactive && props.tasks.find(activeTask)?.id)
const error = ref('')
const fit = new FitAddon()
let screen: Terminal | undefined
let observer: ResizeObserver | undefined
let rendered = ''
let consumed = 0
let completed = false
let writing = false
let inputQueue = Promise.resolve()

function label(value: string) {
  return Array.from(value, (c) => (c.charCodeAt(0) < 32 || c.charCodeAt(0) === 127 ? ' ' : c)).join(
    '',
  )
}

// The registry can deliver the same task several times, or evict old chunks.
// Advance by the absolute chunk offset, even across adjacent identical redraws.
function render() {
  const term = screen
  if (!term || writing) return
  const items = props.tasks
  let i = items.findIndex((t) => t.id === rendered)
  if (i < 0) {
    if (rendered) term.reset()
    rendered = ''
    i = 0
  }
  for (; i < items.length; i++) {
    const t = items[i]!
    let bytes = ''
    const start = t.outputOffset ?? 0
    if (rendered !== t.id) {
      bytes +=
        '\x1b[0m' +
        new Date(t.started).toLocaleTimeString(locale.value) +
        '  $ ' +
        label(t.title) +
        '\r\n'
      rendered = t.id
      consumed = 0
      completed = false
    }
    if (consumed < start) {
      bytes += '\x18\x1b[0m\r\n[' + tr('较早的终端输出已截断') + ']\r\n'
      consumed = start
    }
    const chunks = t.output ?? []
    bytes += chunks.slice(consumed - start).join('')
    consumed = start + chunks.length
    if (!activeTask(t) && !completed) {
      bytes += '\x1b[?1049l\x1b[?25h\x1b[0m\r\n'
      if (t.error) bytes += label(t.error) + '\r\n'
      if (t.recovery)
        bytes += label('[' + t.recovery.code + '] ' + recoveryAdvice(t.recovery)) + '\r\n'
      completed = true
    }
    if (bytes) {
      writing = true
      const savedLine = term.buffer.active.viewportY
      term.write(bytes, () => {
        if (screen !== term) return
        if (props.autoScroll === false) term.scrollToLine(savedLine)
        else if (props.autoScroll) term.scrollToBottom()
        writing = false
        render()
      })
      return
    }
  }
}
function resize() {
  if (!screen || !host.value?.clientWidth || !host.value.clientHeight) return
  fit.fit()
  const { cols, rows } = screen
  emit('resize', cols, rows)
  const job = active.value
  if (job)
    void desktop.ResizeTerminal(job, cols, rows).catch((e) => {
      if (active.value === job) error.value = failureText(e)
    })
}
function send(data: string) {
  const job = active.value
  if (!job || rendered !== job) return
  inputQueue = inputQueue
    .then(async () => {
      for (let pos = 0; pos < data.length;) {
        if (active.value !== job) return
        let end = Math.min(pos + 8192, data.length)
        if (
          end < data.length &&
          data.charCodeAt(end - 1) >= 0xd800 &&
          data.charCodeAt(end - 1) <= 0xdbff
        )
          end--
        await desktop.WriteTerminal(job, data.slice(pos, end))
        pos = end
      }
    })
    .catch((e) => {
      if (active.value === job) error.value = failureText(e)
    })
}
watch(() => props.tasks, render)
watch(active, (job) => {
  if (!screen) return
  screen.options.disableStdin = !job
  error.value = ''
  if (job) {
    resize()
    screen.focus()
  }
})
onMounted(() => {
  const term = new Terminal({
    scrollback: 2000,
    fontSize: 13,
    fontFamily: 'Menlo, Consolas, monospace',
    disableStdin: !active.value,
    theme: { background: '#191a1c', foreground: '#ededee', cursor: '#8dc7a9' },
  })
  screen = term
  term.loadAddon(fit)
  term.open(host.value!)
  term.onData(send)
  observer = new ResizeObserver(resize)
  observer.observe(host.value!)
  resize()
  render()
  if (active.value) term.focus()
})
onBeforeUnmount(() => {
  observer?.disconnect()
  const term = screen
  screen = undefined
  term?.dispose()
})
</script>
<template>
  <div
    class="flex min-h-0 min-w-0 flex-col p-3"
    @keydown.stop
    @click="!active && emit('idleClick')">
    <div ref="host" class="min-h-0 min-w-0 flex-1" :aria-label="tr('SSH 终端屏幕')" />
    <p v-if="error" role="alert" class="text-sm text-error">{{ error }}</p>
  </div>
</template>
