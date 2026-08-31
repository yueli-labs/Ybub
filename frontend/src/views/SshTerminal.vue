<script setup lang="ts">
import { computed, ref, watch, nextTick, onMounted } from 'vue'

import { renderOutput } from '@/utils'
import { useTerminalShortcut } from '@/composables/useTerminalShortcut'

const serverStore = useServerStore()
const terminalStore = useTerminalStore()

const { currentServer } = storeToRefs(serverStore)
const { terminalLogs, currentCommand } = storeToRefs(terminalStore)

const terminalOutput = ref<HTMLDivElement>()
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
const quickCommands = ref<Array<{ name: string; command: string }>>([
  { name: '系统信息', command: 'uname -a' },
  { name: '磁盘使用', command: 'df -h' },
  { name: '内存使用', command: 'free -h' },
  { name: '进程列表', command: 'ps aux | head -20' },
  { name: '网络连接', command: 'netstat -tulpn' },
])

const newCommandName = ref('')
const newCommandValue = ref('')

onMounted(() => {
  loadCommandHistory()
  loadQuickCommands()
})

// 是否有命令正在执行
const isExecuting = computed(() => {
  return terminalLogs.value.some((log) => log.isExecuting)
})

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
    void terminalStore.executeCommand()
    historyIndex.value = -1
    tempCommand.value = ''
  }
}

// 执行快捷命令
const executeQuickCommand = (command: string) => {
  currentCommand.value = command
  nextTick(() => {
    handleExecuteCommand()
  })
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

  // Ctrl+K - 清空输入
  if ((e.ctrlKey || e.metaKey) && e.key === 'k') {
    e.preventDefault()
    currentCommand.value = ''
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

// 自动滚动到底部
const scrollToBottom = () => {
  nextTick(() => {
    if (terminalOutput.value) {
      terminalOutput.value.scrollTop = terminalOutput.value.scrollHeight
    }
  })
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

// 监听日志变化，自动滚动
watch(
  () => terminalLogs.value.map((log) => [log.commandId, log.outputs.length, log.outputs.at(-1)]),
  () => {
    if (autoScrollDown.value) {
      scrollToBottom()
    }
  },
)

// 聚焦输入框
watch(
  () => currentServer.value,
  () => {
    nextTick(() => {
      focusInput()
    })
  },
)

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
    <div>
      <h1 class="text-2xl font-semibold text-highlighted">SSH 终端</h1>
      <p class="mt-1 text-sm text-muted">执行远程命令，实时查看输出</p>
    </div>
    <UEmpty
      v-if="!currentServer"
      icon="i-tabler-terminal-2"
      title="选择一台服务器"
      description="在左侧选择已连接的服务器后开始使用终端。" />
    <UEmpty
      v-else-if="currentServer.status !== 'connected'"
      icon="i-tabler-plug-off"
      title="服务器尚未连接"
      :actions="[
        {
          label: '连接服务器',
          loading: currentServer.status === 'connecting',
          onClick: connectServer,
        },
      ]" />
    <template v-else>
      <div class="flex flex-wrap items-center gap-2">
        <UBadge color="success" variant="subtle" class="mr-auto" icon="i-tabler-server"
          >{{ currentServer.name }} · {{ currentServer.host }}</UBadge
        >
        <UButton
          icon="i-tabler-command"
          color="neutral"
          :variant="showQuickCommands ? 'soft' : 'outline'"
          size="sm"
          @click="showQuickCommands = !showQuickCommands"
          >常用命令</UButton
        >
        <UButton
          icon="i-tabler-history"
          color="neutral"
          :variant="showHistory ? 'soft' : 'outline'"
          size="sm"
          @click="showHistory = !showHistory"
          >历史</UButton
        >
        <UButton
          icon="i-tabler-trash"
          color="neutral"
          variant="outline"
          size="sm"
          :disabled="isExecuting"
          @click="terminalStore.clearTerminal"
          >清屏</UButton
        >
        <USwitch v-model="autoScrollDown" label="自动滚动" size="sm" />
      </div>
      <UCard v-if="showQuickCommands" :ui="{ body: 'space-y-3' }">
        <div class="flex justify-between">
          <h2 class="text-sm font-medium">常用命令</h2>
          <UButton
            icon="i-tabler-plus"
            size="xs"
            variant="soft"
            @click="showAddCommand = !showAddCommand"
            >添加</UButton
          >
        </div>
        <form
          v-if="showAddCommand"
          class="flex flex-wrap gap-2"
          @submit.prevent="handleAddQuickCommand">
          <UInput
            v-model="newCommandName"
            aria-label="命令名称"
            placeholder="命令名称"
            required /><UInput
            v-model="newCommandValue"
            aria-label="命令内容"
            placeholder="例如 ps aux"
            class="flex-1"
            required /><UButton type="submit" size="sm">保存</UButton>
        </form>
        <div class="flex flex-wrap gap-2">
          <UFieldGroup v-for="(cmd, index) in quickCommands" :key="index"
            ><UButton
              color="neutral"
              variant="subtle"
              size="sm"
              :disabled="isExecuting"
              @click="executeQuickCommand(cmd.command)"
              >{{ cmd.name }}</UButton
            ><UButton
              color="neutral"
              variant="subtle"
              size="sm"
              icon="i-tabler-x"
              :aria-label="`删除常用命令 ${cmd.name}`"
              @click="removeQuickCommand(index)"
          /></UFieldGroup>
        </div>
      </UCard>
      <UCard v-if="showHistory" :ui="{ body: 'space-y-3' }">
        <div class="flex items-center gap-2">
          <h2 class="mr-auto text-sm font-medium">命令历史 · {{ commandHistory.length }}</h2>
          <UInput
            v-model="historySearch"
            icon="i-tabler-search"
            placeholder="搜索命令"
            aria-label="搜索历史命令"
            size="sm" /><UButton
            color="error"
            variant="ghost"
            size="sm"
            @click="showClearHistory = true"
            >清空历史</UButton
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
          <p v-if="!filteredHistory.length" class="text-sm text-muted">暂无匹配记录</p>
        </div>
      </UCard>
      <div
        ref="terminalOutput"
        tabindex="0"
        aria-label="终端输出"
        class="min-h-40 flex-1 overflow-auto rounded-xl border border-slate-800 bg-slate-950 p-5 font-mono text-sm text-slate-200"
        @click="focusInput">
        <p v-if="!terminalLogs.length" class="mb-5 text-slate-500">
          连接已就绪。输入命令或选择常用命令。
        </p>
        <div v-for="log in terminalLogs" :key="log.commandId" class="mb-4">
          <div class="flex flex-wrap gap-2">
            <span class="text-slate-500">{{ log.timestamp }}</span
            ><span class="text-teal-400">$</span><span class="break-all">{{ log.command }}</span>
          </div>
          <div
            v-for="(output, index) in log.outputs"
            :key="index"
            class="mt-1 whitespace-pre-wrap break-all"
            v-html="renderOutput(output)" />
        </div>
        <div v-if="!isExecuting" class="flex items-center gap-2">
          <span class="text-teal-400">{{ currentServer.username }}@{{ currentServer.host }} $</span
          ><input
            ref="commandInput"
            v-model="currentCommand"
            aria-label="SSH 命令"
            autocomplete="off"
            spellcheck="false"
            class="min-w-0 flex-1 bg-transparent text-slate-100 outline-none"
            placeholder="输入命令…"
            @keydown="handleKeyDown"
            @keyup.enter="handleExecuteCommand" />
        </div>
        <div v-else class="flex items-center gap-3 text-amber-300">
          <UIcon name="i-tabler-loader-2" class="size-4 animate-spin" /><span>命令执行中…</span
          ><UButton
            color="error"
            variant="soft"
            size="xs"
            icon="i-tabler-player-stop"
            @click.stop="terminalStore.stopCommand"
            >中断</UButton
          >
        </div>
      </div>
      <div class="flex flex-wrap gap-4 text-xs text-muted">
        <span><UKbd>↑↓</UKbd> 历史</span><span><UKbd>Tab</UKbd> 补全</span
        ><span><UKbd>Ctrl C</UKbd> 中断</span><span><UKbd>⌘ / Ctrl L</UKbd> 清屏</span>
      </div>
    </template>
  </div>
  <ConfirmDeleteDialog
    v-model:open="showClearHistory"
    title="清空命令历史？"
    description="这会删除保存在本机的 SSH 命令历史。"
    @confirm="clearHistory" />
</template>
