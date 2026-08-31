<script setup lang="ts">
import type { TabType } from '@/stores/appStore'
const appStore = useAppStore()
const serverStore = useServerStore()
const tabs: { id: TabType; label: string; icon: string }[] = [
  { id: 'servers', label: '服务器', icon: 'i-tabler-server' },
  { id: 'projects', label: 'Docker 项目', icon: 'i-tabler-box' },
  { id: 'backup', label: '备份管理', icon: 'i-tabler-database' },
  { id: 'terminal', label: 'SSH 终端', icon: 'i-tabler-terminal-2' },
]
</script>
<template>
  <aside class="flex w-52 shrink-0 flex-col border-r border-default bg-muted/40 p-4 lg:w-60">
    <p class="mb-3 px-2 text-xs font-medium tracking-widest text-dimmed">工作空间</p>
    <nav class="space-y-1" aria-label="主导航">
      <UButton
        v-for="tab in tabs"
        :key="tab.id"
        :icon="tab.icon"
        :label="tab.label"
        block
        class="justify-start"
        :color="appStore.activeTab === tab.id ? 'primary' : 'neutral'"
        :variant="appStore.activeTab === tab.id ? 'soft' : 'ghost'"
        :aria-current="appStore.activeTab === tab.id ? 'page' : undefined"
        @click="appStore.setActiveTab(tab.id)" />
    </nav>
    <USeparator class="my-5" />
    <div class="mb-3 flex items-center justify-between px-2 text-xs text-muted">
      <span>当前服务器</span><span>{{ serverStore.servers.length }}</span>
    </div>
    <div class="min-h-0 flex-1 space-y-1 overflow-auto">
      <UButton
        v-for="server in serverStore.servers"
        :key="server.id"
        block
        color="neutral"
        :variant="serverStore.currentServerId === server.id ? 'subtle' : 'ghost'"
        class="justify-start"
        @click="serverStore.setCurrentServer(server.id)">
        <span
          class="size-2 shrink-0 rounded-full"
          :class="
            server.status === 'connected'
              ? 'bg-success'
              : server.status === 'connecting'
                ? 'bg-warning animate-pulse'
                : 'bg-dimmed'
          " />
        <span class="truncate">{{ server.name }}</span>
      </UButton>
      <p v-if="!serverStore.servers.length" class="px-2 text-xs leading-6 text-dimmed">
        添加服务器，开始管理你的项目。
      </p>
    </div>
    <div class="mt-4 flex items-center gap-2 border-t border-default pt-4 text-xs text-muted">
      <UIcon name="i-tabler-plug-connected" class="size-4" />{{
        serverStore.connectedServers.length
      }}
      台服务器在线
    </div>
  </aside>
</template>
