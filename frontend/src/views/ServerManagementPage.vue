<script setup lang="ts">
import type { Server } from '@models'
const serverStore = useServerStore()
const projectStore = useProjectStore()
const centerStore = useCenterStore()
const dialog = useDialog<Server>()
const search = ref('')
const view = useStorage<'grid' | 'list'>('server.view.mode', 'grid')
const saving = ref(false)
const deleting = ref(false)
const deleteTarget = ref<Server>()
const showDelete = ref(false)
const filtered = computed(() =>
  serverStore.servers.filter((s) =>
    [s.name, s.host, s.username].some((v) =>
      v.toLowerCase().includes(search.value.trim().toLowerCase()),
    ),
  ),
)
async function save(data: Server) {
  saving.value = true
  try {
    if (dialog.state.mode === 'create') await centerStore.createServer(data)
    else await serverStore.updateServer(data.id, data)
    dialog.close()
  } catch {
    /* The store presents the error; keep the form open. */
  } finally {
    saving.value = false
  }
}
function confirmDelete(server: Server) {
  deleteTarget.value = server
  showDelete.value = true
}
async function remove() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await centerStore.removeServer(deleteTarget.value.id)
    showDelete.value = false
  } catch {
    /* Keep confirmation available for retry. */
  } finally {
    deleting.value = false
  }
}
</script>
<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold text-highlighted">服务器</h1>
        <p class="mt-1 text-sm text-muted">管理 SSH 连接与远程工作环境</p>
      </div>
      <UButton icon="i-tabler-plus" @click="dialog.openCreate">添加服务器</UButton>
    </div>
    <div class="grid grid-cols-3 gap-4">
      <UCard
        ><p class="text-xs text-muted">全部服务器</p>
        <p class="mt-2 text-2xl font-semibold">{{ serverStore.servers.length }}</p></UCard
      >
      <UCard
        ><p class="text-xs text-muted">当前在线</p>
        <p class="mt-2 text-2xl font-semibold text-success">
          {{ serverStore.connectedServers.length }}
        </p></UCard
      >
      <UCard
        ><p class="text-xs text-muted">Docker 项目</p>
        <p class="mt-2 text-2xl font-semibold">{{ projectStore.projects.length }}</p></UCard
      >
    </div>
    <CollectionToolbar
      v-model:search="search"
      v-model:view="view"
      placeholder="搜索服务器名称、主机地址或用户名" />
    <UEmpty
      v-if="!serverStore.servers.length"
      icon="i-tabler-server"
      title="连接你的第一台服务器"
      description="通过 SSH 管理 Docker 项目、执行命令和备份数据。"
      :actions="[{ label: '添加服务器', icon: 'i-tabler-plus', onClick: dialog.openCreate }]" />
    <UEmpty
      v-else-if="!filtered.length"
      icon="i-tabler-search"
      title="没有匹配的服务器"
      description="试试其他名称、地址或用户名。" />
    <div
      v-else
      :class="
        view === 'grid' ? 'grid grid-cols-1 xl:grid-cols-3 md:grid-cols-2 gap-4' : 'space-y-3'
      ">
      <ServerCard
        v-for="server in filtered"
        :key="server.id"
        :server="server"
        :layout="view"
        :project-count="projectStore.getProjectsByServerId(server.id).length"
        @edit="dialog.openUpdate(server)"
        @remove="confirmDelete(server)" />
    </div>
  </div>
  <ServerDialog
    :open="dialog.state.open"
    :mode="dialog.state.mode"
    :initial-data="dialog.initialData.value"
    :saving="saving"
    @close="dialog.close"
    @save="save" />
  <ConfirmDeleteDialog
    v-model:open="showDelete"
    :title="`删除服务器 ${deleteTarget?.name ?? ''}？`"
    description="将删除本地服务器配置及其项目和备份计划。远程文件不会被删除。"
    :loading="deleting"
    @confirm="remove" />
</template>
