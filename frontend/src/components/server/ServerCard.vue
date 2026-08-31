<script setup lang="ts">
import type { Server } from '@models'
const props = defineProps<{ server: Server; projectCount: number; layout: 'grid' | 'list' }>()
defineEmits<{ edit: []; remove: [] }>()
const store = useServerStore()
const connected = computed(() => props.server.status === 'connected')
const connecting = computed(() => props.server.status === 'connecting')
async function connect() {
  try {
    await store.connectServer(props.server.id)
  } catch {
    /* Store reports errors. */
  }
}
</script>
<template>
  <UCard :ui="{ body: layout === 'list' ? 'flex flex-wrap items-center gap-5' : 'space-y-5' }">
    <div class="flex min-w-0 flex-1 items-center gap-3">
      <div class="rounded-lg bg-primary/10 p-2.5">
        <UIcon name="i-tabler-server" class="size-5 text-primary" />
      </div>
      <div class="min-w-0">
        <h2 class="truncate font-semibold text-highlighted">{{ server.name }}</h2>
        <p class="truncate text-sm text-muted">
          {{ server.username }}@{{ server.host }}:{{ server.port }}
        </p>
      </div>
    </div>
    <div class="flex items-center justify-between gap-3 text-sm text-muted">
      <span>{{ projectCount }} 个项目</span>
      <UBadge
        :color="connected ? 'success' : connecting ? 'warning' : 'neutral'"
        variant="subtle"
        >{{ connected ? '已连接' : connecting ? '连接中' : '未连接' }}</UBadge
      >
    </div>
    <div class="flex gap-2">
      <UButton
        v-if="!connected"
        icon="i-tabler-plug-connected"
        :loading="connecting"
        :block="layout === 'grid'"
        @click="connect"
        >连接</UButton
      >
      <UButton
        v-else
        icon="i-tabler-plug-off"
        color="neutral"
        variant="subtle"
        :block="layout === 'grid'"
        @click="store.disconnectServer(server.id)"
        >断开</UButton
      >
      <UButton
        icon="i-tabler-settings"
        color="neutral"
        variant="outline"
        aria-label="编辑服务器"
        @click="$emit('edit')" />
      <UButton
        icon="i-tabler-trash"
        color="error"
        variant="ghost"
        aria-label="删除服务器"
        @click="$emit('remove')" />
    </div>
  </UCard>
</template>
