<script setup lang="ts">
import { failureText } from '@/failure'
import { tr } from '@/i18n'

import { desktop } from '@/desktop'
import type { Server } from '@models'
const props = defineProps<{ server: Server; projectCount: number; layout: 'grid' | 'list' }>()
defineEmits<{ edit: []; remove: [] }>()
const store = useServerStore()
const connected = computed(() => props.server.status === 'connected')
const connecting = computed(() => props.server.status === 'connecting')
const compose = ref('')
const checking = ref(false)
let generation = 0
watch(
  () => [props.server.host, props.server.port, props.server.username, props.server.status],
  () => {
    generation++
    compose.value = ''
    checking.value = false
  },
)
async function checkCompose() {
  const current = ++generation
  checking.value = true
  try {
    const version = await desktop.CheckCompose(props.server.id)
    if (current === generation) compose.value = 'Compose ' + version
  } catch (cause) {
    if (current === generation) compose.value = failureText(cause)
  } finally {
    if (current === generation) checking.value = false
  }
}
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
      <span>{{ projectCount }} {{ tr('个项目') }}</span>
      <UBadge
        :color="connected ? 'success' : connecting ? 'warning' : 'neutral'"
        variant="subtle"
        >{{ connected ? tr('已连接') : connecting ? tr('连接中') : tr('未连接') }}</UBadge
      >
    </div>
    <p v-if="compose" class="break-words text-xs text-muted">{{ compose }}</p>
    <div class="flex flex-wrap gap-2">
      <UButton
        v-if="connected"
        icon="i-tabler-stack-2"
        size="sm"
        color="neutral"
        variant="outline"
        :loading="checking"
        @click="checkCompose"
        >{{ tr('检查 Compose') }}</UButton
      >
      <UButton
        v-if="!connected"
        icon="i-tabler-plug-connected"
        :loading="connecting"
        size="sm"
        @click="connect"
        >{{ tr('连接') }}</UButton
      >
      <UButton
        v-else
        icon="i-tabler-plug-off"
        color="neutral"
        variant="subtle"
        size="sm"
        @click="store.disconnectServer(server.id)"
        >{{ tr('断开') }}</UButton
      >
      <UButton
        icon="i-tabler-settings"
        color="neutral"
        variant="outline"
        :aria-label="tr('编辑服务器')"
        @click="$emit('edit')" />
      <UButton
        icon="i-tabler-trash"
        color="error"
        variant="ghost"
        :aria-label="tr('删除服务器')"
        @click="$emit('remove')" />
    </div>
  </UCard>
</template>
