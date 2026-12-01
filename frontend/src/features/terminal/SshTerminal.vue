<script setup lang="ts">
import { serviceLabel, tr } from '@/i18n'

import { computed, ref, watch, nextTick, onMounted } from 'vue'

import TerminalScreen from './TerminalScreen.vue'
import { useTerminalShortcut } from '@/composables/useTerminalShortcut'

const app = useAppStore()
const serverStore = useServerStore()
const terminalStore = useTerminalStore()

const { currentServer } = storeToRefs(serverStore)
const { terminalTasks, currentCommand } = storeToRefs(terminalStore)

const dimensions = { cols: 80, rows: 24 }
function setSize(cols: number, rows: number) {
  Object.assign(dimensions, { cols, rows })
}
const commandInput = ref<HTMLInputElement>()

// UI 状态
const showQuickCommands = ref(false)
const showHistory = ref(false)
const showClearHistory = ref(false)
const showAddCommand = ref(false)

// 历史记录相关
const commandHistory = ref<string[]>([])
const historyIndex = ref(-1)
const historySearch = ref('')
const tempCommand = ref('') // 临时保存当前输入

// 常用命令
const quickCommands = ref<Array<{ name: string; command: string; builtin?: boolean }>>([
  { builtin: true, name: '系统信息', command: 'uname -a' },
  { builtin: true, name: '磁盘使用', command: 'df -h' },
  { builtin: true, name: '内存使用', command: 'free -h' },
  { builtin: true, name: '进程列表', command: 'ps aux | head -20' },
  { builtin: true, name: '网络连接', command: 'netstat -tulpn' },
])

const newCommandName = ref('')
const newCommandValue = ref('')

onMounted(() => {
  loadCommandHistory()
  loadQuickCommands()
})

// 是否有命令正在执行
const isExecuting = computed(() => terminalStore.isExecuting)

// 过滤后的历史记录
const filteredHistory = computed(() => {
  if (!historySearch.value) {
    return commandHistory.value.slice().reverse().slice(0, 50)
  }
  return commandHistory.value
    .filter((cmd) => cmd.toLowerCase().includes(historySearch.value.toLowerCase()))
    .reverse()
    .slice(0, 50)
})

// 执行命令
const handleExecuteCommand = () => {
  if (currentCommand.value.trim() && !isExecuting.value) {
    // 添加到历史记录
    addToHistory(currentCommand.value.trim())
    void terminalStore.executeCommand(dimensions.cols, dimensions.rows)
    historyIndex.value = -1
    tempCommand.value = ''
  }
}

// 执行快捷命令
const executeQuickCommand = (command: string) => {
  currentCommand.value = command
  handleExecuteCommand()
}

// 添加到历史记录
const addToHistory = (command: string) => {
  // 避免重复的连续命令
  if (commandHistory.value[commandHistory.value.length - 1] !== command) {
    commandHistory.value.push(command)
    // 限制历史记录数量
    if (commandHistory.value.length > 1000) {
      commandHistory.value = commandHistory.value.slice(-1000)
    }
    saveCommandHistory()
  }
}

// 键盘事件处理
const handleKeyDown = (e: KeyboardEvent) => {
  // 上箭头 - 上一条历史
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (commandHistory.value.length === 0) return

    if (historyIndex.value === -1) {
      tempCommand.value = currentCommand.value
      historyIndex.value = commandHistory.value.length - 1
    } else if (historyIndex.value > 0) {
      historyIndex.value--
    }
    currentCommand.value = commandHistory.value[historyIndex.value]
  }

  // 下箭头 - 下一条历史
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (historyIndex.value === -1) return

    if (historyIndex.value < commandHistory.value.length - 1) {
      historyIndex.value++
      currentCommand.value = commandHistory.value[historyIndex.value]
    } else {
      historyIndex.value = -1
      currentCommand.value = tempCommand.value
    }
  }

  // Ctrl+L - 清屏
  if ((e.ctrlKey || e.metaKey) && e.key === 'l' && !isExecuting.value) {
    e.preventDefault()
    terminalStore.clearTerminal()
  }

  // Tab - 简单的自动补全（可以根据需求扩展）
  if (e.key === 'Tab') {
    e.preventDefault()
    const cmd = currentCommand.value.trim()
    const commonCommands = [
      'ls',
      'cd',
      'pwd',
      'cat',
      'grep',
      'find',
      'docker',
      'systemctl',
      'vim',
      'nano',
    ]
    const matches = commonCommands.filter((c) => c.startsWith(cmd))
    if (matches.length === 1) {
      currentCommand.value = matches[0] + ' '
    }
  }
}

// 添加常用命令
const handleAddQuickCommand = () => {
  if (newCommandName.value.trim() && newCommandValue.value.trim()) {
    quickCommands.value.push({
      name: newCommandName.value.trim(),
      command: newCommandValue.value.trim(),
    })
    saveQuickCommands()
    newCommandName.value = ''
    newCommandValue.value = ''
    showAddCommand.value = false
  }
}

// 删除常用命令
const removeQuickCommand = (index: number) => {
  quickCommands.value.splice(index, 1)
  saveQuickCommands()
}

// 清空历史记录
const clearHistory = () => {
  {
    showClearHistory.value = false
    commandHistory.value = []
    historyIndex.value = -1
    saveCommandHistory()
  }
}

// 聚焦输入框
function selectHistory(command: string) {
  currentCommand.value = command
  focusInput()
}

const focusInput = () => {
  commandInput.value?.focus()
}

// 本地存储
const HISTORY_KEY = 'ssh_terminal_history'
const QUICK_COMMANDS_KEY = 'ssh_quick_commands'
const autoScrollDown = ref(true)

const saveCommandHistory = () => {
  try {
    localStorage.setItem(HISTORY_KEY, JSON.stringify(commandHistory.value))
  } catch (e) {
    console.error('Failed to save command history:', e)
  }
}

const loadCommandHistory = () => {
  try {
    const saved = localStorage.getItem(HISTORY_KEY)
    if (saved) {
      commandHistory.value = JSON.parse(saved)
    }
  } catch (e) {
    console.error('Failed to load command history:', e)
  }
}

const saveQuickCommands = () => {
  try {
    localStorage.setItem(QUICK_COMMANDS_KEY, JSON.stringify(quickCommands.value))
  } catch (e) {
    console.error('Failed to save quick commands:', e)
  }
}

const loadQuickCommands = () => {
  try {
    const saved = localStorage.getItem(QUICK_COMMANDS_KEY)
    if (saved) {
      quickCommands.value = JSON.parse(saved)
    }
  } catch (e) {
    console.error('Failed to load quick commands:', e)
  }
}

watch(isExecuting, (running) => {
  if (!running) nextTick(focusInput)
})
// 聚焦输入框
watch(
  () => currentServer.value?.id,
  () => {
    historyIndex.value = -1
    tempCommand.value = ''
    nextTick(() => {
      focusInput()
    })
  },
)

const targets = computed(() =>
  serverStore.servers.map((s) => ({
    label: `${s.name} · ${s.host}:${s.port}`,
    value: s.id,
  })),
)
const moreActions = computed(() => [
  {
    label: tr('命令历史'),
    icon: 'i-tabler-history',
    onSelect: () => {
      showHistory.value = !showHistory.value
    },
  },
  {
    label: tr('清屏'),
    icon: 'i-tabler-clear-all',
    disabled: isExecuting.value,
    onSelect: () => terminalStore.clearTerminal(),
  },
])
async function connectServer() {
  if (!currentServer.value) return
  try {
    await serverStore.connectServer(currentServer.value.id)
  } catch {
    /* Store reports errors. */
  }
}
useTerminalShortcut(isExecuting, () => terminalStore.stopCommand())
</script>
<template>
  <div class="flex h-full min-h-0 flex-col gap-5">
    <header class="flex items-center justify-between gap-4 flex-wrap">
      <h1 class="text-2xl font-semibold tracking-tight text-highlighted">{{ tr('SSH 终端') }}</h1>
      <div v-if="targets.length" class="inline-flex flex-wrap items-center gap-1.75">
        <label class="text-[13px] text-muted" for="terminal-target">{{ tr('目标服务器') }}</label>
        <USelect
          id="terminal-target"
          class="min-w-52 max-w-[min(22rem,100%)]"
          icon="i-tabler-server-2"
          :model-value="serverStore.currentServerId || undefined"
          :items="targets"
          :placeholder="tr('选择服务器')"
          @update:model-value="(id) => id && serverStore.setCurrentServer(id)" />
      </div>
    </header>
    <UEmpty
      v-if="!currentServer"
      icon="i-tabler-terminal-2"
      :title="tr('选择一台服务器')"
      :description="
        targets.length ? tr('选择目标服务器后即可连接。') : tr('添加服务器后即可使用 SSH 终端。')
      "
      :actions="
        targets.length ? [] : [{ label: tr('添加服务器'), onClick: () => app.create('server') }]
      " />
    <UEmpty
      v-else-if="currentServer.status !== 'connected'"
      icon="i-tabler-plug-off"
      :title="tr('服务器尚未连接')"
      :actions="[
        {
          label: tr('连接服务器'),
          loading: currentServer.status === 'connecting',
          onClick: connectServer,
        },
      ]" />
    <template v-else>
      <div class="flex flex-wrap items-center gap-2">
        <UBadge color="success" variant="subtle" class="mr-auto" icon="i-tabler-server">{{
          tr('已连接')
        }}</UBadge>
        <UButton
          icon="i-tabler-command"
          color="neutral"
          :variant="showQuickCommands ? 'soft' : 'outline'"
          size="sm"
          @click="showQuickCommands = !showQuickCommands"
          >{{ tr('常用命令') }}</UButton
        >
        <UDropdownMenu :items="moreActions">
          <UButton
            icon="i-tabler-dots"
            color="neutral"
            variant="outline"
            size="sm"
            :aria-label="tr('更多终端操作')"
            >{{ tr('更多') }}</UButton
          >
        </UDropdownMenu>
        <USwitch v-model="autoScrollDown" :label="tr('自动滚动')" size="sm" />
      </div>
      <UCard v-if="showQuickCommands" :ui="{ body: 'space-y-3' }">
        <div class="flex justify-between">
          <h2 class="text-sm font-medium">{{ tr('常用命令') }}</h2>
          <UButton
            icon="i-tabler-plus"
            size="xs"
            variant="soft"
            @click="showAddCommand = !showAddCommand"
            >{{ tr('添加') }}</UButton
          >
        </div>
        <form
          v-if="showAddCommand"
          class="flex flex-wrap gap-2"
          @submit.prevent="handleAddQuickCommand">
          <UInput
            v-model="newCommandName"
            :aria-label="tr('命令名称')"
            :placeholder="tr('命令名称')"
            required /><UInput
            v-model="newCommandValue"
            :aria-label="tr('命令内容')"
            :placeholder="tr('例如 ps aux')"
            class="flex-1"
            required /><UButton type="submit" size="sm">{{ tr('保存') }}</UButton>
        </form>
        <div class="flex flex-wrap gap-2">
          <UFieldGroup v-for="(cmd, index) in quickCommands" :key="index"
            ><UButton
              color="neutral"
              variant="subtle"
              size="sm"
              :disabled="isExecuting"
              @click="executeQuickCommand(cmd.command)"
              >{{ cmd.builtin ? serviceLabel(cmd.name) : cmd.name }}</UButton
            ><UButton
              color="neutral"
              variant="subtle"
              size="sm"
              icon="i-tabler-x"
              :aria-label="
                tr('删除常用命令 {name}', { name: cmd.builtin ? serviceLabel(cmd.name) : cmd.name })
              "
              @click="removeQuickCommand(index)"
          /></UFieldGroup>
        </div>
      </UCard>
      <UCard v-if="showHistory" :ui="{ body: 'space-y-3' }">
        <div class="flex items-center gap-2">
          <h2 class="mr-auto text-sm font-medium">
            {{ tr('命令历史 ·') }} {{ commandHistory.length }}
          </h2>
          <UInput
            v-model="historySearch"
            icon="i-tabler-search"
            :placeholder="tr('搜索命令')"
            :aria-label="tr('搜索历史命令')"
            size="sm" /><UButton
            color="error"
            variant="ghost"
            size="sm"
            @click="showClearHistory = true"
            >{{ tr('清空历史') }}</UButton
          >
        </div>
        <div class="max-h-40 space-y-1 overflow-auto">
          <UButton
            v-for="(cmd, index) in filteredHistory"
            :key="index"
            color="neutral"
            variant="ghost"
            block
            class="justify-start font-mono"
            :disabled="isExecuting"
            @click="selectHistory(cmd)"
            >{{ cmd }}</UButton
          >
          <p v-if="!filteredHistory.length" class="text-sm text-muted">{{ tr('暂无匹配记录') }}</p>
        </div>
      </UCard>
      <div
        class="flex min-h-48 flex-1 flex-col overflow-hidden rounded-lg border border-[#3c3e42] bg-console text-console-text">
        <TerminalScreen
          :key="currentServer.id"
          class="flex-1"
          :tasks="terminalTasks"
          interactive
          :auto-scroll="autoScrollDown"
          @resize="setSize"
          @idle-click="focusInput" />
        <div
          class="flex min-h-11 items-center gap-2 border-t border-white/15 px-4 font-mono text-sm">
          <template v-if="!isExecuting">
            <span class="text-console-prompt"
              >{{ currentServer.username }}@{{ currentServer.host }} $</span
            >
            <input
              ref="commandInput"
              v-model="currentCommand"
              :aria-label="tr('SSH 命令')"
              autocomplete="off"
              spellcheck="false"
              class="min-w-0 flex-1 bg-transparent text-console-text outline-none"
              :placeholder="tr('输入命令…')"
              @keydown="handleKeyDown"
              @keyup.enter="handleExecuteCommand" />
          </template>
          <template v-else>
            <UIcon name="i-tabler-terminal-2" class="text-console-prompt" />
            <span class="mr-auto text-console-muted">{{ tr('命令运行中') }}</span>
            <UButton
              color="error"
              variant="soft"
              size="xs"
              icon="i-tabler-player-stop"
              @click="terminalStore.stopCommand"
              >{{ tr('中断') }}</UButton
            >
          </template>
        </div>
      </div>
      <div class="flex flex-wrap gap-4 text-xs text-muted">
        <span><UKbd>↑↓</UKbd> {{ tr('历史') }}</span
        ><span><UKbd>Tab</UKbd> {{ tr('补全') }}</span
        ><span><UKbd>Ctrl C</UKbd> {{ tr('中断') }}</span
        ><span><UKbd>⌘ / Ctrl L</UKbd> {{ tr('清屏') }}</span>
      </div>
    </template>
  </div>
  <ConfirmDeleteDialog
    v-model:open="showClearHistory"
    :title="tr('清空命令历史？')"
    :description="tr('这会删除保存在本机的 SSH 命令历史。')"
    @confirm="clearHistory" />
</template>
