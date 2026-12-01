<script setup lang="ts">
import { tr } from '@/i18n'

import BackupCard from './BackupCard.vue'
const search = ref('')
const view = useStorage<'grid' | 'list'>('backup.view.mode', 'list')
const { available, groups } = useProjectGroups(search, true)
</script>
<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-highlighted">{{ tr('备份管理') }}</h1>
      <p class="mt-1 text-sm text-muted">{{ tr('把远程项目数据安全地保留在本机') }}</p>
    </div>
    <CollectionToolbar
      v-model:search="search"
      v-model:view="view"
      :placeholder="tr('搜索项目名称、备份计划或服务器')" />
    <UEmpty
      v-if="!available.length"
      icon="i-tabler-database"
      :title="tr('还没有备份项目')"
      :description="tr('在项目设置中配置数据库备份，或为文件目录启用备份计划。')" />
    <UEmpty v-else-if="!groups.length" icon="i-tabler-search" :title="tr('没有匹配的备份任务')" />
    <section v-for="group in groups" :key="group.server.id" class="space-y-3">
      <div class="flex items-center gap-2 text-sm">
        <UIcon name="i-tabler-server" class="size-4 text-primary" />
        <h2 class="font-medium">{{ group.server.name }}</h2>
        <UBadge color="neutral" variant="subtle" size="sm"
          >{{ group.projects.length }} {{ tr('个项目') }}</UBadge
        >
      </div>
      <div :class="view === 'grid' ? 'grid grid-cols-1 xl:grid-cols-2 gap-4' : 'space-y-3'">
        <BackupCard
          v-for="project in group.projects"
          :key="project.id"
          :project="project"
          :server-status="group.server.status"
          :layout="view" />
      </div>
    </section>
  </div>
</template>
