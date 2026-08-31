<script setup lang="ts">
import type { Project } from '@models'
const serverStore = useServerStore()
const projectStore = useProjectStore()
const centerStore = useCenterStore()
const dialog = useDialog<Project>()
const search = ref('')
const view = useStorage<'grid' | 'list'>('project.view.mode', 'list')
const { available, groups } = useProjectGroups(search)
const saving = ref(false)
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
    if (dialog.state.mode === 'create') await centerStore.createProject(project)
    else await projectStore.updateProject(project.id, project)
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
  <div class="space-y-6">
    <div class="flex items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold text-highlighted">Docker 项目</h1>
        <p class="mt-1 text-sm text-muted">部署、管理和观察远程 Compose 项目</p>
      </div>
      <UButton
        icon="i-tabler-plus"
        :disabled="!serverStore.currentServer"
        @click="dialog.openCreate"
        >添加项目</UButton
      >
    </div>
    <UAlert
      v-if="!serverStore.currentServer"
      icon="i-tabler-info-circle"
      color="neutral"
      variant="subtle"
      title="先添加或选择一台服务器，再创建项目。" />
    <CollectionToolbar
      v-model:search="search"
      v-model:view="view"
      placeholder="搜索项目名称、路径或服务器" />
    <UEmpty
      v-if="!available.length"
      icon="i-tabler-box"
      title="还没有 Docker 项目"
      description="添加远程 Compose 目录，开始管理容器。"
      :actions="[
        {
          label: '添加项目',
          icon: 'i-tabler-plus',
          disabled: !serverStore.currentServer,
          onClick: dialog.openCreate,
        },
      ]" />
    <UEmpty v-else-if="!groups.length" icon="i-tabler-search" title="没有匹配的项目" />
    <section v-for="group in groups" :key="group.server.id" class="space-y-3">
      <div class="flex items-center gap-2 text-sm">
        <UIcon name="i-tabler-server" class="size-4 text-primary" />
        <h2 class="font-medium">{{ group.server.name }}</h2>
        <UBadge color="neutral" variant="subtle" size="sm">{{ group.projects.length }}</UBadge
        ><UBadge
          :color="group.server.status === 'connected' ? 'success' : 'neutral'"
          variant="soft"
          size="sm"
          >{{ group.server.status === 'connected' ? '已连接' : '未连接' }}</UBadge
        >
      </div>
      <div :class="view === 'grid' ? 'grid grid-cols-1 xl:grid-cols-2 gap-4' : 'space-y-3'">
        <ProjectCard
          v-for="project in group.projects"
          :key="project.id"
          :project="project"
          :server-status="group.server.status"
          :layout="view"
          @edit="dialog.openUpdate(project)"
          @remove="confirmDelete(project)" />
      </div>
    </section>
  </div>
  <ProjectDialog
    :open="dialog.state.open"
    :mode="dialog.state.mode"
    :initial-data="dialog.initialData.value"
    :server-name="serverName"
    :saving="saving"
    @close="dialog.close"
    @save="save" />
  <ConfirmDeleteDialog
    v-model:open="showDelete"
    :title="`删除项目 ${deleteTarget?.name ?? ''}？`"
    description="将移除本地项目配置和自动备份计划，远程容器与文件保持不变。"
    :loading="deleting"
    @confirm="remove" />
</template>
