<script setup lang="ts">
import { tr } from '@/i18n'

import ServerCard from './ServerCard.vue'
import ServerDialog from './ServerDialog.vue'
import type { Server } from '@models'
const serverStore = useServerStore()

const projectStore = useProjectStore()
const centerStore = useCenterStore()
const dialog = useDialog<Server>()
const app = useAppStore()
watch(
  () => app.createTarget,
  (value) => {
    if (value === 'server') {
      app.createTarget = null
      dialog.openCreate()
    }
  },
  { immediate: true },
)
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
        <h1 class="text-2xl font-semibold tracking-tight text-highlighted">{{ tr('服务器') }}</h1>
        <p class="mt-1 text-sm text-muted">{{ tr('管理 SSH 连接与远程工作环境') }}</p>
      </div>
      <UButton v-if="serverStore.servers.length" icon="i-tabler-plus" @click="dialog.openCreate">{{
        tr('添加服务器')
      }}</UButton>
    </div>
    <section
      v-if="!serverStore.servers.length"
      class="grid min-h-80 items-center gap-8 overflow-hidden rounded-2xl border border-default bg-default p-8 lg:grid-cols-[minmax(160px,0.8fr)_1.5fr] lg:p-12">
      <div
        class="grid min-h-32 place-items-center self-stretch rounded-xl bg-muted bg-[radial-gradient(var(--ui-border-accented)_1px,transparent_1px)] bg-size-[14px_14px] text-6xl text-primary"
        aria-hidden="true">
        <UIcon name="i-tabler-server-2" />
      </div>
      <div>
        <h2 class="text-xl font-semibold tracking-tight text-highlighted">
          {{ tr('连接第一台服务器') }}
        </h2>
        <p class="mt-2 mb-5 max-w-sm text-sm leading-6 text-muted">
          {{ tr('保存 SSH 地址和登录方式，即可管理这台主机的 Compose 项目与备份。') }}
        </p>
        <UButton icon="i-tabler-plus" @click="dialog.openCreate">{{ tr('添加服务器') }}</UButton>
      </div>
    </section>
    <CollectionToolbar
      v-if="serverStore.servers.length"
      v-model:search="search"
      v-model:view="view"
      :placeholder="tr('搜索服务器名称、主机地址或用户名')" />
    <UEmpty
      v-if="serverStore.servers.length && !filtered.length"
      icon="i-tabler-search"
      :title="tr('没有匹配的服务器')"
      :description="tr('试试其他名称、地址或用户名。')" />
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
    :title="tr('删除服务器 {name}？', { name: deleteTarget?.name ?? '' })"
    :description="tr('将删除本地服务器配置及其项目和备份计划。远程文件不会被删除。')"
    :loading="deleting"
    @confirm="remove" />
</template>
