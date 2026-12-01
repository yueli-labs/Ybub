<script setup lang="ts">
import { failureText } from '@/failure'
import { tr } from '@/i18n'

import PreferenceRow from './PreferenceRow.vue'
import { Clipboard } from '@wailsio/runtime'
import { MCP } from '@/desktop'

const state = shallowRef<Awaited<ReturnType<typeof MCP.Settings>>>()
const busy = ref(false)
const error = ref('')
const failedChange = ref<boolean>()
const formats = computed(
  () =>
    [
      { value: 'json', label: tr('通用 JSON') },
      { value: 'vscode', label: 'VS Code' },
      { value: 'codex', label: tr('Codex 命令') },
    ] as const,
)
const format = ref<(typeof formats.value)[number]['value']>('json')
const toast = useToast()
const windows = /Win/.test(navigator.platform)
let generation = 0

function shellArg(value: string) {
  return "'" + value.replaceAll("'", windows ? "''" : "'\\''") + "'"
}
const clientConfig = computed(() => {
  if (!state.value) return ''
  const { executable, configPath } = state.value
  if (format.value === 'codex') {
    return `codex mcp add ybub --env ${shellArg('YBUB_CONFIG=' + configPath)} -- ${shellArg(executable)} mcp`
  }
  const server = { command: executable, args: ['mcp'], env: { YBUB_CONFIG: configPath } }
  const config =
    format.value === 'vscode'
      ? { servers: { ybub: { type: 'stdio', ...server } } }
      : { mcpServers: { ybub: server } }
  return JSON.stringify(config, null, 2)
})
const instructions = computed(() => ({
  json: tr(
    '将 ybub 条目加入 Claude Desktop 等客户端的 mcpServers 配置。手动配置时，选择 stdio 并填写相同的命令、参数和环境变量。',
  ),
  vscode: tr('将 ybub 条目加入 VS Code 的 mcp.json 文件中的 servers 对象。'),
  codex: windows
    ? tr('在 PowerShell 运行此命令，将 YBub 注册到 Codex。')
    : tr('在本机终端运行此命令，将 YBub 注册到 Codex。'),
}))

async function refresh() {
  if (busy.value) return
  const request = ++generation
  try {
    const next = await MCP.Settings()
    if (request === generation) {
      state.value = next
      error.value = ''
    }
  } catch (e) {
    if (request === generation) {
      state.value = undefined
      error.value = failureText(e)
    }
  }
}
onMounted(refresh)
useEventListener(window, 'focus', refresh)

async function setEnabled(enabled: boolean) {
  if (busy.value) return
  ++generation
  busy.value = true
  error.value = ''
  failedChange.value = undefined
  try {
    await MCP.SetEnabled(enabled)
  } catch (e) {
    error.value = failureText(e)
    failedChange.value = enabled
  } finally {
    try {
      state.value = await MCP.Settings()
    } catch (e) {
      state.value = undefined
      error.value = failureText(e)
    }
    busy.value = false
  }
}
function retry() {
  if (failedChange.value !== undefined) return setEnabled(failedChange.value)
  if (state.value?.issue) return setEnabled(true)
  return refresh()
}
async function copy() {
  try {
    await Clipboard.SetText(clientConfig.value)
    toast.add({
      title: format.value === 'codex' ? tr('已复制 Codex 命令') : tr('已复制 MCP 配置'),
      color: 'success',
    })
  } catch (e) {
    toast.add({ title: tr('复制失败'), description: failureText(e), color: 'error' })
  }
}
</script>
<template>
  <section class="work-panel">
    <PanelHeading :title="tr('MCP 接入')" icon="i-tabler-plug-connected" class="bg-muted"
      ><StateBadge
        v-if="state"
        :tone="state.listening ? 'good' : state.enabled ? 'danger' : 'quiet'"
        >{{
          state.listening ? tr('正在监听') : state.enabled ? tr('通道异常') : tr('已关闭')
        }}</StateBadge
      ></PanelHeading
    >
    <PreferenceRow
      control="mcp-enabled"
      :label="tr('允许本机 Agent 连接')"
      :description="
        tr(
          'Claude Desktop、VS Code、Codex 等客户端可通过本机 stdio 接入。关闭后已提交的任务继续运行。',
        )
      "
      ><USwitch
        id="mcp-enabled"
        :aria-label="tr('允许本机 Agent 连接')"
        :model-value="state?.enabled ?? false"
        :disabled="!state || busy"
        @update:model-value="setEnabled"
    /></PreferenceRow>
    <div v-if="error || state?.issue" role="alert" class="px-5 pb-3 text-[13px] text-danger">
      {{ error || state?.issue }}
      <UButton size="xs" variant="ghost" :disabled="busy" @click="retry">{{ tr('重试') }}</UButton>
    </div>
    <details v-if="state" class="border-t border-default">
      <summary class="cursor-pointer px-5 py-3 text-sm font-[550] text-primary">
        {{ tr('客户端接入配置') }}
      </summary>
      <div class="grid gap-2 px-5 pb-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <SegmentedPicker v-model="format" :options="formats" :aria-label="tr('客户端配置格式')" />
          <UButton size="xs" color="neutral" variant="outline" icon="i-tabler-copy" @click="copy">{{
            tr('复制')
          }}</UButton>
        </div>
        <pre
          class="wrap-anywhere whitespace-pre-wrap rounded-md border border-default bg-canvas px-3 py-2.5 font-mono text-xs tabular-nums"
          >{{ clientConfig }}</pre>
        <p class="text-[13px] text-muted">{{ instructions[format] }}</p>
      </div>
    </details>
  </section>
</template>
