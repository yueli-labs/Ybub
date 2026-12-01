<script setup lang="ts">
import type { Task } from '@models'
import { activeTask, taskStatus, useTasks } from './store'
defineProps<{ task: Task; compact?: boolean }>()
const tasks = useTasks()
const TerminalScreen = defineAsyncComponent(() => import('@/features/terminal/TerminalScreen.vue'))
</script>
<template>
  <section
    :class="
      compact
        ? 'rounded-b border-l-2 border-selection-border text-muted'
        : 'rounded-lg border border-[#3c3e42] bg-console text-console-text'
    ">
    <header
      v-if="!compact || activeTask(task)"
      class="flex items-center gap-2 border-b border-default px-4 py-3 text-xs">
      <UIcon
        name="i-tabler-terminal-2"
        class="size-4"
        :class="compact ? 'text-primary' : 'text-console-prompt'" />
      <strong class="truncate">{{ task.title }}</strong><span class="ml-auto shrink-0">{{
        taskStatus(task.state)
      }}</span>
      <UButton
        v-if="activeTask(task)"
        size="xs"
        variant="soft"
        color="warning"
        :disabled="task.state === 'cancelling'"
        @click="tasks.cancel(task.id)"
        >取消</UButton
      >
    </header>
    <TerminalScreen v-if="task.kind === 'ssh' && !task.archived" :tasks="[task]" class="h-72" />
    <div
      v-else
      tabindex="0"
      aria-label="运行输出"
      class="max-h-72 overflow-auto px-4 py-3 font-mono text-xs leading-6">
      <p v-if="!task.output?.length" :class="compact ? 'text-muted' : 'text-console-muted'">
        {{
          task.archived
            ? task.state === 'interrupted'
              ? '应用退出时尚未收到结果，请重新检查远端状态。'
              : '历史记录保留执行结果，详细输出仅在执行当次可见。'
            : activeTask(task)
              ? '等待远端输出…'
              : '没有输出'
        }}
      </p>
      <pre
        v-for="(line, index) in task.output"
        :key="index"
        class="whitespace-pre-wrap break-all"
        >{{ line }}</pre>
      <p
        v-if="task.error"
        class="whitespace-pre-wrap break-all"
        :class="compact ? 'text-danger' : 'text-amber-300'">
        {{ task.error }}
      </p>
    </div>
  </section>
</template>
