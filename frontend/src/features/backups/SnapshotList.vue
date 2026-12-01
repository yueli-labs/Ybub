<script setup lang="ts">
import { failureText } from '@/failure'
import { tr } from '@/i18n'

import RestoreDialog from './RestoreDialog.vue'
import { formatDate } from '@/utils'
import type { Snapshot } from '@models'
import { desktop } from '@/desktop'
import { activeTask, taskStatus, useTasks } from '@/features/tasks/store'
const props = defineProps<{ projectId: string; canRestore?: boolean }>()
const restoreItem = ref<Snapshot>()
const tasks = useTasks()
const verifying = computed(() =>
  tasks.items.some(
    (t) => t.projectId === props.projectId && t.kind === 'verify' && !t.archived && !t.finished,
  ),
)
const results = computed(() => {
  const messages = new Map<string, string>()
  for (const task of tasks.items) {
    if (
      task.projectId !== props.projectId ||
      task.kind !== 'verify' ||
      !task.snapshotId ||
      messages.has(task.snapshotId)
    )
      continue
    messages.set(
      task.snapshotId,
      activeTask(task) ? tr('校验中…') : tr('文件校验 · ') + (task.error || taskStatus(task.state)),
    )
  }
  return messages
})
function fileSize(bytes: number) {
  if (bytes < 1024) return bytes + ' B'
  const units = ['KiB', 'MiB', 'GiB', 'TiB']
  let value = bytes / 1024
  let unit = 0
  while (value >= 1024 && unit < units.length - 1) {
    value /= 1024
    unit++
  }
  return value.toLocaleString('zh-CN', { maximumFractionDigits: 2 }) + ' ' + units[unit]
}
const snapshots = shallowRef<Snapshot[]>([])
const error = ref('')
const loading = ref(true)
const latest = computed(
  () =>
    tasks.items.find(
      (t) =>
        t.projectId === props.projectId && ['backup', 'restore'].includes(t.kind) && t.finished,
    )?.id,
)
watch(
  [() => props.projectId, latest],
  async ([id], _, cleanup) => {
    let current = true
    cleanup(() => {
      current = false
    })
    loading.value = true
    error.value = ''
    snapshots.value = []
    try {
      const items = await desktop.ListSnapshots(id!)
      if (current) snapshots.value = items
    } catch (cause) {
      if (current) error.value = failureText(cause)
    } finally {
      if (current) loading.value = false
    }
  },
  { immediate: true },
)
</script>
<template>
  <section class="space-y-3 rounded-xl border border-default bg-default p-4">
    <h3 class="text-sm font-semibold text-highlighted">{{ tr('本地快照') }}</h3>
    <p v-if="error" class="text-sm text-error">{{ error }}</p>
    <p v-else-if="loading || !snapshots.length" class="text-sm text-muted">
      {{ loading ? tr('正在读取快照…') : tr('尚无已完成的快照') }}
    </p>
    <ul v-else class="max-h-60 divide-y divide-default overflow-auto">
      <li v-for="item in snapshots" :key="item.directory" class="py-2">
        <div class="flex items-center gap-2 text-sm">
          <UIcon name="i-tabler-file-check" class="text-success" />{{
            formatDate(item.completedAt)
          }}
          <UButton
            v-if="item.integrity && item.id"
            size="xs"
            variant="soft"
            icon="i-tabler-shield-check"
            class="ml-auto"
            :disabled="verifying"
            @click="tasks.start(desktop.VerifySnapshot(projectId, item.id))"
            >{{ tr('校验文件') }}</UButton
          >
          <UButton
            v-if="canRestore && item.id && item.integrity"
            size="xs"
            variant="outline"
            color="warning"
            icon="i-tabler-history"
            @click="restoreItem = item"
            >{{ tr('回滚数据库') }}</UButton
          >
        </div>
        <p v-if="item.integrity" class="mt-1 text-xs text-muted">
          {{ item.integrity.files }} {{ tr('个文件 ·') }}
          {{ fileSize(item.integrity.bytes) }}
        </p>
        <p class="mt-1 select-all break-all font-mono text-xs text-muted">{{ item.directory }}</p>
        <p v-if="item.id && results.has(item.id)" class="mt-1 text-sm" role="status">
          {{ results.get(item.id) }}
        </p>
      </li>
    </ul>
    <RestoreDialog
      v-if="restoreItem"
      :project-id="projectId"
      :snapshot="restoreItem"
      @close="restoreItem = undefined" />
  </section>
</template>
