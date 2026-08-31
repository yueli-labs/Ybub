<script setup lang="ts">
import { ProjectStatus, type Project } from '@models'
import { validateSchedule } from '@/utils'
import { createProjectDraft } from '@/drafts'
const props = defineProps<{
  open: boolean
  mode: 'create' | 'update'
  initialData: Project | null
  serverName?: string
  saving: boolean
}>()
const emit = defineEmits<{ close: []; save: [project: Project] }>()
const project = reactive(createProjectDraft())
const preset = ref('0 2 * * *')
const schedules = [
  { label: '每天凌晨 2:00', value: '0 2 * * *' },
  { label: '每周日凌晨 2:00', value: '0 2 * * 0' },
  { label: '每月 1 日凌晨 2:00', value: '0 2 1 * *' },
  { label: '自定义 Cron 表达式', value: 'custom' },
]
watch(
  () => props.open,
  (open) => {
    if (!open) return
    Object.assign(project, createProjectDraft(props.initialData))
    preset.value = schedules.some((s) => s.value === project.schedule) ? project.schedule : 'custom'
  },
)
watch(preset, (value: string) => {
  if (value !== 'custom') project.schedule = value
})
const scheduleError = computed(() =>
  project.enableBackup ? validateSchedule(project.schedule) : undefined,
)
const valid = computed(
  () =>
    project.name.trim() &&
    project.path.trim() &&
    (!project.enableBackup || (project.dataPath?.trim() && !scheduleError.value)),
)
function save() {
  if (!valid.value || props.saving) return
  emit('save', {
    ...project,
    name: project.name.trim(),
    path: project.path.trim(),
    backupStatus: !project.enableBackup
      ? ProjectStatus.ProjectBackupStatusStopped
      : !props.initialData?.enableBackup
        ? ProjectStatus.ProjectBackupStatusRunning
        : project.backupStatus,
  })
}
</script>
<template>
  <UModal
    :open="open"
    :title="mode === 'create' ? '添加 Docker 项目' : '编辑 Docker 项目'"
    :description="`服务器：${serverName ?? '未选择'}`"
    :dismissible="!saving"
    @update:open="
      (value: boolean) => {
        if (!value && !saving) emit('close')
      }
    ">
    <template #body
      ><form id="project-form" class="space-y-4" @submit.prevent="save">
        <UFormField label="项目名称" required
          ><UInput
            v-model="project.name"
            autofocus
            placeholder="我的 Web 应用"
            class="w-full"
            required
        /></UFormField>
        <UFormField label="项目路径" description="远程 docker-compose.yml 所在目录" required
          ><UInput v-model="project.path" placeholder="/home/user/my-app" class="w-full" required
        /></UFormField>
        <UFormField
          label="数据目录"
          description="远程数据卷目录，备份时下载到本机"
          :required="project.enableBackup"
          ><UInput
            v-model="project.dataPath"
            placeholder="/home/user/my-app/data"
            class="w-full"
            :required="project.enableBackup"
        /></UFormField>
        <USeparator />
        <USwitch
          v-model="project.enableBackup"
          label="启用自动备份"
          description="应用运行时按照计划备份到本机" />
        <template v-if="project.enableBackup">
          <UFormField label="备份频率"
            ><USelect v-model="preset" :items="schedules" class="w-full"
          /></UFormField>
          <UFormField
            v-if="preset === 'custom'"
            label="Cron 表达式"
            description="五段格式：分 时 日 月 周（本机时区）"
            :error="scheduleError"
            ><UInput v-model="project.schedule" placeholder="0 3 * * *" class="w-full"
          /></UFormField>
        </template></form
    ></template>
    <template #footer
      ><div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="outline" :disabled="saving" @click="emit('close')"
          >取消</UButton
        ><UButton type="submit" form="project-form" :disabled="!valid" :loading="saving"
          >保存</UButton
        >
      </div></template
    >
  </UModal>
</template>
