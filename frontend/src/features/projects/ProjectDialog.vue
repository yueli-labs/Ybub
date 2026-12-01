<script setup lang="ts">
import { failureText } from '@/failure'
import { tr } from '@/i18n'

import { ProjectStatus, type Project } from '@models'
import { desktop } from '@/desktop'
import { validateSchedule } from '@/utils'
import { createProjectDraft } from '@/drafts'
const props = defineProps<{
  open: boolean
  mode: 'create' | 'update'
  initialData: Project | null
  serverName?: string
  saving: boolean
  directories: boolean
}>()
const emit = defineEmits<{ close: []; save: [project: Project] }>()
const project = reactive(createProjectDraft())
const preset = ref('0 2 * * *')
const engine = ref('none')
const recipient = ref('')
const service = ref('')
const databaseNames = ref('')
const engines = computed(() => [
  { label: tr('关闭'), value: 'none' },
  { label: 'PostgreSQL', value: 'postgresql' },
  { label: 'Vaultwarden SQLite', value: 'vaultwarden-sqlite' },
])
const names = computed(() =>
  databaseNames.value
    .trim()
    .split(/[\s,，]+/)
    .filter(Boolean),
)
const databaseSource = computed(() =>
  project.inspectOnly && engine.value !== 'none'
    ? {
        engine: engine.value,
        recipient: recipient.value.trim(),
        service: service.value.trim(),
        databases: engine.value === 'postgresql' ? names.value : [],
      }
    : undefined,
)
const schedules = computed(() => [
  { label: tr('每天凌晨 2:00'), value: '0 2 * * *' },
  { label: tr('每周日凌晨 2:00'), value: '0 2 * * 0' },
  { label: tr('每月 1 日凌晨 2:00'), value: '0 2 1 * *' },
  { label: tr('自定义 Cron 表达式'), value: 'custom' },
])
watch(
  () => props.open,
  (open) => {
    if (!open) return
    Object.assign(project, createProjectDraft(props.initialData))
    engine.value = project.databaseBackup?.engine ?? 'none'
    recipient.value = project.databaseBackup?.recipient ?? ''
    service.value = project.databaseBackup?.service ?? ''
    databaseNames.value = project.databaseBackup?.databases?.join(', ') ?? ''
    preset.value = schedules.value.some((s) => s.value === project.schedule)
      ? project.schedule
      : 'custom'
  },
  { immediate: true },
)
watch(preset, (value: string) => {
  if (value !== 'custom') project.schedule = value
})
const scheduleError = computed(() =>
  project.enableBackup ? validateSchedule(project.schedule) : undefined,
)
const valid = computed(
  () =>
    !!project.syncLocal?.trim() === !!project.syncRemote?.trim() &&
    project.name.trim() &&
    (!databaseSource.value || !!recipient.value.trim()) &&
    (!databaseSource.value ||
      (/^[a-z0-9][a-z0-9_-]*$/.test(service.value.trim()) &&
        (engine.value !== 'postgresql' ||
          (names.value.length > 0 &&
            names.value.every((n) => /^[A-Za-z0-9_][A-Za-z0-9_-]{0,62}$/.test(n)) &&
            new Set(names.value).size === names.value.length)))) &&
    (project.inspectOnly
      ? /^[a-z0-9][a-z0-9_-]*$/.test(project.name.trim())
      : project.path.trim() &&
        (!project.enableBackup || (project.dataPath?.trim() && !scheduleError.value))),
)
const toast = useToast()
async function chooseLocal() {
  try {
    const path = await desktop.ChooseSyncDirectory()
    if (path) project.syncLocal = path
  } catch (e) {
    toast.add({ title: tr('无法选择目录'), description: failureText(e), color: 'error' })
  }
}
function save() {
  if (!valid.value || props.saving) return
  const directories = {
    syncLocal: project.syncLocal?.trim(),
    syncRemote: project.syncRemote?.trim(),
  }
  if (props.directories && props.initialData) {
    emit('save', { ...props.initialData, ...directories })
    return
  }
  emit('save', {
    ...project,
    ...directories,
    databaseBackup: databaseSource.value,
    name: project.name.trim(),
    recoveryKey: databaseSource.value ? project.recoveryKey?.trim() : undefined,
    path: project.inspectOnly ? '' : project.path.trim(),
    dataPath: project.inspectOnly ? '' : project.dataPath,
    enableBackup: !project.inspectOnly && project.enableBackup,
    schedule: project.inspectOnly ? '' : project.schedule,
    backupStatus:
      project.inspectOnly || !project.enableBackup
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
    :title="
      directories
        ? tr('文件同步目录 · ') + project.name
        : mode === 'create'
          ? tr('添加 Docker 项目')
          : tr('编辑 Docker 项目')
    "
    :description="tr('服务器：{name}', { name: serverName ?? tr('未选择') })"
    :dismissible="!saving"
    @update:open="
      (value: boolean) => {
        if (!value && !saving) emit('close')
      }
    ">
    <template #body
      ><form id="project-form" class="space-y-4" @submit.prevent="save">
        <template v-if="!directories">
          <USwitch
            v-model="project.inspectOnly"
            :label="tr('按名称接入已有部署')"
            :description="tr('按 Compose 项目名巡检，可单独选择数据库备份。')" />
          <UFormField :label="project.inspectOnly ? tr('Compose 项目名') : tr('项目名称')" required
            ><UInput
              v-model="project.name"
              autofocus
              :placeholder="project.inspectOnly ? 'my-web-app' : tr('我的 Web 应用')"
              :pattern="project.inspectOnly ? '[a-z0-9][a-z0-9_\\-]*' : undefined"
              class="w-full"
              required
          /></UFormField>
          <template v-if="project.inspectOnly">
            <UFormField :label="tr('手动数据库备份')"
              ><USelect v-model="engine" :items="engines" class="w-full"
            /></UFormField>
            <UFormField
              v-if="engine !== 'none'"
              :label="tr('恢复私钥路径')"
              :description="tr('留空使用此服务器的 SSH 私钥')"
              ><UInput v-model="project.recoveryKey" placeholder="~/.ssh/id_ed25519" class="w-full"
            /></UFormField>
            <UFormField v-if="engine !== 'none'" :label="tr('Compose 数据库服务名')" required
              ><UInput v-model="service" class="w-full" required
            /></UFormField>
            <UFormField
              v-if="engine !== 'none'"
              :label="tr('备份加密公钥')"
              :description="tr('OpenSSH RSA 或 Ed25519 公钥；恢复时使用配对私钥。')"
              required>
              <UInput v-model="recipient" placeholder="ssh-ed25519 …" class="w-full" required />
            </UFormField>
            <UFormField
              v-if="engine === 'postgresql'"
              :label="tr('要备份的逻辑库')"
              :description="tr('多个库名用逗号分隔')"
              required
              ><UInput v-model="databaseNames" class="w-full" required
            /></UFormField>
          </template>
          <template v-else>
            <UFormField
              :label="tr('项目路径')"
              :description="tr('远程 docker-compose.yml 所在目录')"
              required
              ><UInput
                v-model="project.path"
                placeholder="/home/user/my-app"
                class="w-full"
                required
            /></UFormField>
            <UFormField
              :label="tr('数据目录')"
              :description="tr('填写备份产物或普通文件的目录。运行中的数据库应先导出。')"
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
              :label="tr('启用自动备份')"
              :description="tr('应用运行时按照计划备份到本机')" />
            <template v-if="project.enableBackup">
              <UFormField :label="tr('备份频率')"
                ><USelect v-model="preset" :items="schedules" class="w-full"
              /></UFormField>
              <UFormField
                v-if="preset === 'custom'"
                :label="tr('Cron 表达式')"
                :description="tr('五段格式：分 时 日 月 周（本机时区）')"
                :error="scheduleError"
                ><UInput v-model="project.schedule" placeholder="0 3 * * *" class="w-full"
              /></UFormField> </template
          ></template>
        </template>
        <component
          :is="directories ? 'div' : 'details'"
          :open="!directories && !!project.syncLocal"
          class="space-y-3">
          <summary v-if="!directories" class="cursor-pointer text-sm font-medium">
            {{ tr('文件同步目录') }}
          </summary>
          <UFormField :label="tr('本机目录')"
            ><div class="flex gap-2">
              <UInput
                v-model="project.syncLocal"
                class="flex-1"
                :placeholder="tr('选择或输入本机目录')" /><UButton
                type="button"
                color="neutral"
                variant="outline"
                @click="chooseLocal"
                >{{ tr('选择') }}</UButton
              >
            </div></UFormField
          >
          <UFormField
            :label="tr('服务器目录')"
            :description="tr('填写存放图片或其他业务文件的目录。两端目录均需已存在。')"
            ><UInput
              v-model="project.syncRemote"
              placeholder="/srv/gallery/data/images"
              class="w-full"
          /></UFormField>
        </component></form
    ></template>
    <template #footer
      ><div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="outline" :disabled="saving" @click="emit('close')">{{
          tr('取消')
        }}</UButton><UButton
          type="submit"
          form="project-form"
          :disabled="!valid"
          :loading="saving"
          >{{ tr('保存') }}</UButton
        >
      </div></template
    >
  </UModal>
</template>
