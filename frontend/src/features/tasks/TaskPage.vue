<script setup lang="ts">
import { tr } from '@/i18n'

import { formatDate } from '@/utils'
import { taskTitle, useTasks, taskStatus, activeTask } from './store'
import TaskOutput from './TaskOutput.vue'
const tasks = useTasks()
const filter = ref<'all' | 'active'>('all')
const rows = computed(() => tasks.items.filter((t) => filter.value === 'all' || activeTask(t)))
const selected = computed(() => rows.value.find((t) => t.id === tasks.selected) ?? rows.value[0])
</script>
<template>
  <div class="space-y-6">
    <header class="flex items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-highlighted">{{ tr('任务记录') }}</h1>
        <p class="mt-1 text-sm text-muted">{{ tr('最近 64 次项目操作、SSH 命令与备份') }}</p>
      </div>
      <UButton icon="i-tabler-refresh" color="neutral" variant="outline" @click="tasks.refresh()">{{
        tr('刷新')
      }}</UButton>
    </header>
    <UAlert
      v-if="tasks.error"
      :title="tr('读取任务失败')"
      :description="tasks.error"
      color="error" />
    <div class="flex gap-2">
      <UButton size="sm" :variant="filter === 'all' ? 'soft' : 'ghost'" @click="filter = 'all'"
        >{{ tr('全部') }} {{ tasks.items.length }}</UButton
      ><UButton
        size="sm"
        :variant="filter === 'active' ? 'soft' : 'ghost'"
        @click="filter = 'active'"
        >{{ tr('执行中') }} {{ tasks.items.filter(activeTask).length }}</UButton
      >
    </div>
    <UEmpty
      v-if="!rows.length"
      icon="i-tabler-activity"
      :title="filter === 'active' ? tr('当前没有执行中的任务') : tr('还没有任务记录')"
      :description="tr('执行项目操作或开始备份后，可在这里查看结果。')" />
    <div v-else class="grid items-start gap-5 xl:grid-cols-[minmax(260px,2fr)_minmax(0,3fr)]">
      <div class="overflow-hidden rounded-xl border border-default bg-default">
        <button
          v-for="task in rows"
          :key="task.id"
          class="flex w-full items-center gap-3 border-b border-default px-4 py-4 text-left text-sm last:border-b-0 hover:bg-elevated/70 focus-visible:outline-primary aria-pressed:bg-primary/5 aria-pressed:shadow-[inset_3px_0_var(--ui-primary)]"
          :aria-pressed="selected?.id === task.id"
          @click="tasks.selected = task.id">
          <UIcon
            :name="task.kind === 'backup' ? 'i-tabler-database' : 'i-tabler-terminal-2'"
            class="size-5 shrink-0 text-primary" /><span class="min-w-0 flex-1"
            ><strong class="block truncate">{{ taskTitle(task) }}</strong
            ><small class="text-xs text-muted"
              >{{ task.target }} · {{ formatDate(task.started) }}</small
            ></span
          ><small class="text-xs text-muted">{{ taskStatus(task.state) }}</small>
        </button>
      </div>
      <TaskOutput v-if="selected" :task="selected" />
    </div>
  </div>
</template>
