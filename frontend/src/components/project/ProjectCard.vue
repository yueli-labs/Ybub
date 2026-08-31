<script setup lang="ts">
import { formatCron } from '@/utils'
import type { Project } from '@models'
const props = defineProps<{ project: Project; serverStatus: string; layout: 'grid' | 'list' }>()
defineEmits<{ edit: []; remove: [] }>()
const docker = useDockerStore()
const busy = ref(false)
async function run(action: (id: string) => Promise<void>) {
  busy.value = true
  try {
    await action(props.project.id)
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
        <UIcon name="i-tabler-box" class="size-5 text-primary" />
        <h3 class="truncate font-semibold text-highlighted">{{ project.name }}</h3>
        <UBadge
          :color="
            project.status === 'running'
              ? 'success'
              : project.status === 'error'
                ? 'error'
                : 'neutral'
          "
          size="sm"
          variant="subtle"
          >{{
            project.status === 'running' ? '运行中' : project.status === 'error' ? '错误' : '已停止'
          }}</UBadge
        >
      </div>
      <p class="truncate text-sm text-muted" :title="project.path">{{ project.path }}</p>
      <p v-if="project.dataPath" class="truncate text-xs text-muted">
        数据目录 · {{ project.dataPath }}
      </p>
      <p v-if="project.enableBackup" class="text-xs text-primary">
        自动备份 · {{ formatCron(project.schedule) }}
      </p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <UButton
        icon="i-tabler-download"
        color="neutral"
        variant="outline"
        size="sm"
        :disabled="serverStatus !== 'connected' || busy"
        @click="run(docker.dockerPull)"
        >Pull</UButton
      >
      <UButton
        icon="i-tabler-player-play"
        color="neutral"
        variant="outline"
        size="sm"
        :disabled="serverStatus !== 'connected' || busy"
        @click="run(docker.dockerUp)"
        >启动</UButton
      >
      <UButton
        icon="i-tabler-player-stop"
        color="neutral"
        variant="outline"
        size="sm"
        :disabled="serverStatus !== 'connected' || busy"
        @click="run(docker.dockerDown)"
        >停止</UButton
      >
      <UButton
        icon="i-tabler-file-text"
        color="neutral"
        variant="outline"
        size="sm"
        :disabled="serverStatus !== 'connected' || busy"
        @click="run(docker.dockerLogs)"
        >日志</UButton
      >
      <UButton
        icon="i-tabler-settings"
        color="neutral"
        variant="ghost"
        size="sm"
        aria-label="编辑项目"
        @click="$emit('edit')" />
      <UButton
        icon="i-tabler-trash"
        color="error"
        variant="ghost"
        size="sm"
        aria-label="删除项目"
        @click="$emit('remove')" />
    </div>
  </UCard>
</template>
