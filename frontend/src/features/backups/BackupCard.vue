<script setup lang="ts">
import { recoveryAdvice } from '@/failure'
import { tr } from '@/i18n'

import SnapshotList from '@/features/backups/SnapshotList.vue'
const expanded = ref(false)
import { formatDate, formatCron } from '@/utils'
import type { Project } from '@models'
const props = defineProps<{ project: Project; serverStatus: string; layout: 'grid' | 'list' }>()
const backup = useBackupStore()
const busy = ref(false)
const running = computed(() => props.project.backupStatus === 'running')
const source = computed(() => {
  const db = props.project.databaseBackup
  if (!db) return props.project.dataPath || tr('未配置数据目录')
  return db.engine === 'postgresql'
    ? 'PostgreSQL · ' + db.databases?.join('、')
    : 'Vaultwarden · db.sqlite3'
})
async function run(action: (project: Project) => Promise<unknown>) {
  busy.value = true
  try {
    await action(props.project)
  } catch {
    /* Store reports errors. */
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <UCard :ui="{ body: layout === 'list' ? 'flex flex-wrap items-center gap-5' : 'space-y-5' }">
    <div class="min-w-0 flex-1 space-y-2">
      <div class="flex items-center gap-2">
        <UIcon name="i-tabler-database" class="size-5 text-primary" />
        <h3 class="font-semibold text-highlighted">{{ project.name }}</h3>
        <UBadge
          :color="running ? 'success' : project.backupStatus === 'error' ? 'error' : 'neutral'"
          variant="subtle"
          size="sm"
          >{{
            project.databaseBackup
              ? tr('手动备份')
              : running
                ? tr('计划已启用')
                : project.backupStatus === 'error'
                  ? tr('错误')
                  : tr('已暂停')
          }}</UBadge
        >
      </div>
      <p v-if="project.enableBackup" class="text-sm text-muted">
        {{ formatCron(project.schedule) }}
      </p>
      <p class="truncate text-xs text-muted" :title="source">
        {{ source }}
      </p>
      <div class="flex flex-wrap gap-x-5 gap-y-1 text-xs text-muted">
        <span>{{ tr('上次备份 ·') }} {{ formatDate(project.lastBackup) }}</span
        ><span v-if="running">{{ tr('下次备份 ·') }} {{ formatDate(project.nextBackup) }}</span>
      </div>
    </div>
    <p v-if="project.lastBackupError" class="text-sm text-error">
      {{ tr('上次备份失败：') }}{{ project.lastBackupError }}
      <span v-if="project.lastBackupRecovery">{{
        recoveryAdvice(project.lastBackupRecovery)
      }}</span>
    </p>
    <div class="flex flex-wrap gap-2">
      <UButton
        icon="i-tabler-history"
        size="sm"
        color="neutral"
        variant="ghost"
        @click="expanded = !expanded"
        >{{ expanded ? tr('收起') : tr('快照') }}</UButton
      >
      <UButton
        icon="i-tabler-download"
        :disabled="serverStatus !== 'connected' || (!project.dataPath && !project.databaseBackup)"
        :loading="busy || backup.active[project.id]"
        @click="run(backup.runBackupNow)"
        >{{ tr('立即备份') }}</UButton><UButton
        v-if="project.enableBackup"
        :icon="running ? 'i-tabler-player-pause' : 'i-tabler-player-play'"
        color="neutral"
        variant="outline"
        :disabled="busy"
        @click="run(backup.toggleBackupStatus)"
        >{{ running ? tr('暂停') : tr('启用') }}</UButton
      >
    </div>
    <SnapshotList
      v-if="expanded"
      :can-restore="!!project.databaseBackup"
      :project-id="project.id"
      class="basis-full" />
  </UCard>
</template>
