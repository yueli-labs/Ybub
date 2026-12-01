<script setup lang="ts">
import { tr } from '@/i18n'

import ProjectDialog from './ProjectDialog.vue'
import ProjectDetail from '@/features/projects/ProjectDetail.vue'
import type { Project } from '@models'
const serverStore = useServerStore()
const projectStore = useProjectStore()
const centerStore = useCenterStore()
const dialog = useDialog<Project>()
const app = useAppStore()
const current = computed(() => projectStore.current)
watch(
  () => app.createTarget,
  (value) => {
    if (value === 'project') {
      app.createTarget = null
      dialog.openCreate()
    }
  },
  { immediate: true },
)
const saving = ref(false)
const directorySettings = ref(false)
function editProject(project: Project, directories = false) {
  directorySettings.value = directories
  dialog.openUpdate(project)
}
const deleting = ref(false)
const deleteTarget = ref<Project>()
const showDelete = ref(false)
const serverName = computed(() =>
  dialog.state.mode === 'update'
    ? serverStore.getServerById(dialog.initialData.value?.serverId ?? '')?.name
    : serverStore.currentServer?.name,
)
async function save(project: Project) {
  saving.value = true
  try {
    if (dialog.state.mode === 'create') {
      await centerStore.createProject(project)
      projectStore.select(project.id)
    } else await projectStore.updateProject(project.id, project)
    dialog.close()
  } catch {
    /* Store reports errors. */
  } finally {
    saving.value = false
  }
}
function confirmDelete(project: Project) {
  deleteTarget.value = project
  showDelete.value = true
}
async function remove() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await centerStore.removeProject(deleteTarget.value.id)
    showDelete.value = false
  } catch {
    /* Keep confirmation open. */
  } finally {
    deleting.value = false
  }
}
</script>
<template>
  <ProjectDetail
    v-if="current && serverStore.currentServer"
    :key="current.id"
    :project="current"
    :server="serverStore.currentServer"
    @edit="(directories) => editProject(current!, directories)"
    @remove="confirmDelete(current)" />
  <div v-else class="grid min-h-[55vh] content-center justify-items-center gap-3.5 text-muted">
    <UIcon class="size-[42px] text-primary" name="i-tabler-stack-2" />
    <h1 class="text-2xl font-semibold tracking-tight text-highlighted">
      {{ serverStore.currentServer ? serverStore.currentServer.name : tr('项目工作台') }}
    </h1>
    <p>
      {{
        serverStore.currentServer
          ? tr('为这台服务器添加第一个 Compose 项目。')
          : tr('添加服务器后，即可管理远程项目。')
      }}
    </p>
    <UButton
      icon="i-tabler-plus"
      @click="serverStore.currentServer ? dialog.openCreate() : app.create('server')"
      >{{ serverStore.currentServer ? tr('添加项目') : tr('添加服务器') }}</UButton
    >
  </div>
  <ProjectDialog
    :open="dialog.state.open"
    :mode="dialog.state.mode"
    :directories="dialog.state.mode === 'update' && directorySettings"
    :initial-data="dialog.initialData.value"
    :server-name="serverName"
    :saving="saving"
    @close="dialog.close"
    @save="save" />
  <ConfirmDeleteDialog
    v-model:open="showDelete"
    :title="tr('删除项目 {name}？', { name: deleteTarget?.name ?? '' })"
    :description="tr('将移除本地项目配置和自动备份计划，远程容器与文件保持不变。')"
    :loading="deleting"
    @confirm="remove" />
</template>
