<script setup lang="ts">
import { tr } from '@/i18n'

const app = useAppStore()
const servers = useServerStore()
const projects = useProjectStore()
const term = ref('')
const search = useTemplateRef<HTMLInputElement>('search')
const expanded = reactive<Record<string, boolean>>({})
const mac = /Mac/.test(navigator.platform)
const groups = computed(() => {
  const query = term.value.trim().toLowerCase()
  return servers.servers
    .map((server) => {
      const all = projects.getProjectsByServerId(server.id)
      const matches = [server.name, server.host].some((v) => v.toLowerCase().includes(query))
      const rows = matches
        ? all
        : all.filter((p) => [p.name, p.path].some((v) => v.toLowerCase().includes(query)))
      return { server, rows, visible: matches || rows.length > 0 }
    })
    .filter((g) => g.visible)
})
function isExpanded(id: string) {
  return !!term.value.trim() || (expanded[id] ?? servers.currentServerId === id)
}
function toggle(id: string) {
  const wasOpen = isExpanded(id)
  if (id !== servers.currentServerId) {
    servers.setCurrentServer(id)
    expanded[id] = true
  } else expanded[id] = !wasOpen
}
function select(id: string) {
  projects.select(id)
  expanded[servers.currentServerId] = true
  app.setActiveTab('projects')
}
function addProject(serverId: string) {
  servers.setCurrentServer(serverId)
  app.create('project')
}
useEventListener(window, 'keydown', (e) => {
  if (
    (mac ? e.metaKey : e.ctrlKey) &&
    e.key.toLowerCase() === 'k' &&
    !document.querySelector('[role="dialog"]')
  ) {
    e.preventDefault()
    search.value?.focus()
    search.value?.select()
  }
})
</script>
<template>
  <aside
    class="flex w-(--rail-width) shrink-0 flex-col border-r border-default bg-default px-3.25 pt-5.5"
    :aria-label="tr('环境和项目')">
    <label
      class="flex h-[34px] items-center gap-1.75 rounded-[7px] border border-default bg-muted px-2 text-dimmed focus-within:outline-2 focus-within:outline-offset-1 focus-within:outline-primary"
      ><UIcon name="i-tabler-search" /><input
        ref="search"
        class="w-0 flex-1 bg-transparent text-[13px] text-default outline-none"
        v-model="term"
        :aria-label="tr('搜索环境或项目')"
        :placeholder="tr('搜索环境或项目')"
        @keydown.esc="term = ''" /><kbd
        class="whitespace-nowrap rounded-[3px] border border-default px-0.75 py-px font-mono text-[10px]"
        >{{ mac ? '⌘' : 'Ctrl' }} K</kbd
      ></label
    >
    <div
      class="mt-5 mr-0.5 mb-2 ml-2 flex items-center justify-between text-[13px] font-semibold text-muted">
      <h2>{{ tr('环境') }}</h2>
      <UButton
        icon="i-tabler-plus"
        :aria-label="tr('添加服务器')"
        color="neutral"
        variant="ghost"
        size="xs"
        @click="app.create('server')" />
    </div>
    <div class="min-h-0 flex-1 overflow-auto">
      <div v-for="{ server, rows } in groups" :key="server.id" class="mb-1.75">
        <button
          class="flex min-h-[37px] w-full items-center gap-2 rounded-md px-2 py-1.25 text-left leading-[1.4] hover:bg-muted hover:text-default text-[15px] max-[1151px]:gap-1.25 max-[1151px]:px-1 max-[1151px]:text-sm"
          :aria-expanded="isExpanded(server.id)"
          @click="toggle(server.id)">
          <UIcon
            :name="isExpanded(server.id) ? 'i-tabler-chevron-down' : 'i-tabler-chevron-right'"
            class="w-3 text-dimmed" />
          <UIcon class="size-[17px]" name="i-tabler-server-2" /><strong
            class="truncate"
            :title="server.name"
            >{{ server.name }}</strong
          >
          <span
            class="ml-auto inline-flex shrink-0 items-center gap-1 whitespace-nowrap rounded bg-muted px-1.25 py-0.5 text-[11px] text-dimmed data-[status=connected]:bg-selection data-[status=connected]:text-primary data-[status=connecting]:text-warning"
            :data-status="server.status"
            ><i class="size-[5px] rounded-full bg-current" />{{
              server.status === 'connected'
                ? tr('已连接')
                : server.status === 'connecting'
                  ? tr('连接中')
                  : tr('未连接')
            }}</span
          >
        </button>
        <div v-if="isExpanded(server.id)" class="mt-0.5 mb-1.5 ml-3.5 border-l border-default pl-2">
          <button
            v-for="p in rows"
            :key="p.id"
            class="flex min-h-[37px] w-full items-center gap-2 rounded-md px-2 py-1.25 text-left leading-[1.4] hover:bg-muted hover:text-default text-[15px] font-medium text-muted aria-[current=page]:bg-selection aria-[current=page]:text-primary aria-[current=page]:shadow-current"
            :aria-current="
              projects.current?.id === p.id && app.activeTab === 'projects' ? 'page' : undefined
            "
            @click="select(p.id)">
            <UIcon name="i-tabler-stack-2" /><span class="truncate" :title="p.name">{{
              p.name
            }}</span>
          </button>
          <button
            v-if="!term"
            class="flex min-h-[37px] w-full items-center gap-2 rounded-md px-2 py-1.25 text-left leading-[1.4] hover:bg-muted hover:text-default text-[13px] text-dimmed"
            @click="addProject(server.id)">
            <UIcon name="i-tabler-plus" />{{ tr('添加项目') }}
          </button>
        </div>
      </div>
      <p v-if="!groups.length" class="p-2 text-[13px] text-dimmed">
        {{ term ? tr('没有匹配的环境或项目') : tr('尚未添加服务器') }}
      </p>
    </div>
    <div
      class="flex items-center gap-2.25 border-t border-default px-1.25 py-3.5 text-[13px] text-dimmed">
      <UIcon name="i-tabler-network" /><span
        >{{ servers.connectedServers.length }} / {{ servers.servers.length }}
        {{ tr('台服务器已连接') }}</span
      >
    </div>
  </aside>
</template>
