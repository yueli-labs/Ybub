<script setup lang="ts">
import { failureText } from '@/failure'
import { serviceLabel, tr } from '@/i18n'

import type { Project, Server, SyncPreview } from '@models'
import { desktop } from '@/desktop'
import { taskTitle, useTasks, activeTask, taskStatus } from '@/features/tasks/store'
import TaskOutput from '@/features/tasks/TaskOutput.vue'
const props = defineProps<{ project: Project; server: Server }>()
const emit = defineEmits<{ edit: [] }>()
const tasks = useTasks()
const preview = shallowRef<SyncPreview>()
const differences = computed(() =>
  preview.value ? [...preview.value.changes, ...(preview.value.retainedFiles ?? [])] : [],
)
const loading = ref('')
const direction = ref('pull')
const directions = computed(() => [
  { label: tr('服务器 → 本机'), value: 'pull' },
  { label: tr('本机 → 服务器'), value: 'push' },
])
const origins = computed<Record<string, string>>(() => ({
  local: tr('本机已改'),
  remote: tr('服务器已改'),
  both: tr('两端都已改'),
  'local-only': tr('仅在本机'),
  'remote-only': tr('仅在服务器'),
  unknown: tr('无共同版本'),
}))
let pending: ReturnType<typeof desktop.PreviewSync> | undefined
function cancelPreview() {
  const request = pending
  pending = undefined
  void request?.cancel()
  if (request) loading.value = ''
}
onScopeDispose(cancelPreview)
const error = ref('')
const page = ref(0)
const latest = computed(() =>
  tasks.items.find(
    (t) => t.projectId === props.project.id && ['sync_pull', 'sync_push'].includes(t.kind),
  ),
)
const busy = computed(() => !!loading.value || !!(latest.value && activeTask(latest.value)))
watch(
  () => [props.project.syncLocal, props.project.syncRemote, props.server.host],
  () => {
    cancelPreview()
    preview.value = undefined
    error.value = ''
  },
)
async function apply(plan: SyncPreview) {
  const id = await tasks.start(desktop.ApplySync(props.project.id, plan.direction, plan.digest))
  if (id) preview.value = undefined
}
async function start(action: 'quick' | 'full' | 'transfer') {
  if (busy.value) return
  loading.value = action
  error.value = ''
  preview.value = undefined
  page.value = 0
  const check = action === 'full' ? desktop.VerifySync : desktop.PreviewSync
  const request = check(props.project.id, direction.value)
  pending = request
  try {
    const plan = await request
    if (pending !== request) return
    preview.value = plan
    if (
      action === 'transfer' &&
      plan.changes.length &&
      !plan.changes.some((c) => c.action === '覆盖' || c.changedOn === 'both')
    )
      await apply(plan)
  } catch (e) {
    if (pending === request) error.value = failureText(e)
  } finally {
    if (pending === request) {
      pending = undefined
      loading.value = ''
    }
  }
}
async function confirm() {
  if (!preview.value || busy.value) return
  loading.value = 'apply'
  try {
    await apply(preview.value)
  } finally {
    loading.value = ''
  }
}
</script>
<template>
  <section class="work-panel">
    <PanelHeading :title="tr('文件同步')" icon="i-tabler-arrows-exchange"
      ><UButton
        icon="i-tabler-settings"
        size="sm"
        color="neutral"
        variant="ghost"
        @click="emit('edit')"
        >{{ tr('设置目录') }}</UButton
      ></PanelHeading
    >
    <div v-if="project.syncLocal && project.syncRemote" class="space-y-4 p-4">
      <dl class="px-4 text-[13px] max-[1151px]:px-2.75">
        <FactRow :label="tr('本机目录')"
          ><span class="font-mono tabular-nums break-all">{{ project.syncLocal }}</span></FactRow
        >
        <FactRow :label="server.name"
          ><span class="font-mono tabular-nums break-all">{{ project.syncRemote }}</span></FactRow
        >
      </dl>
      <p class="text-sm text-muted">
        {{ tr('拉取和推送都忽略 .DS_Store，保留目标端独有的文件。上传前需在本机确认两次。') }}
      </p>
      <div class="flex flex-wrap items-center gap-2">
        <USelect
          v-model="direction"
          :aria-label="tr('同步方向')"
          :items="directions"
          :disabled="busy"
          @update:model-value="preview = undefined" />
        <UButton
          icon="i-tabler-list-search"
          :disabled="busy"
          :loading="loading === 'quick'"
          @click="start('quick')"
          >{{ tr('检查变化') }}</UButton
        >
        <UButton
          icon="i-tabler-shield-check"
          variant="outline"
          :disabled="busy"
          :loading="loading === 'full'"
          @click="start('full')"
          >{{ tr('完整 SHA-256 校验') }}</UButton
        >
        <UButton
          :icon="direction === 'pull' ? 'i-tabler-download' : 'i-tabler-upload'"
          variant="soft"
          :disabled="busy"
          :loading="loading === 'transfer'"
          @click="start('transfer')"
          >{{ direction === 'pull' ? tr('从服务器拉取') : tr('推送到服务器') }}</UButton
        >
      </div>
      <p v-if="error" role="alert" class="text-sm text-error">{{ error }}</p>
      <div v-if="preview" class="space-y-2 border-t border-default pt-4">
        <p class="text-sm">
          {{
            preview.changes.length
              ? (preview.direction === 'pull' ? tr('即将写入本机') : tr('即将写入服务器')) +
                ' · ' +
                preview.changes.length +
                tr(' 项')
              : tr('此方向没有待传输文件')
          }}
          ·
          {{
            tr('已跳过 {same} 个相同文件，保留 {kept} 个目标端文件。', {
              same: preview.unchanged,
              kept: preview.retained,
            })
          }}
        </p>
        <p class="text-xs text-muted">
          {{ preview.scan.mode === 'full' ? tr('完整校验') : tr('快速检查') }} ·
          {{
            tr('已计算 {hashed} 个文件的哈希，复用 {reused} 个文件哈希。', {
              hashed: preview.scan.localHashed + preview.scan.remoteHashed,
              reused: preview.scan.localReused + preview.scan.remoteReused,
            })
          }}
        </p>
        <ul v-if="differences.length" class="max-h-60 overflow-auto divide-y divide-default">
          <li
            v-for="c in differences.slice(page * 100, (page + 1) * 100)"
            :key="c.path"
            class="flex gap-3 py-1 text-sm">
            <span class="shrink-0">{{ serviceLabel(c.action) }}</span><span
              class="shrink-0 text-muted"
              >{{ origins[c.changedOn] }}</span
            ><code class="break-all">{{ c.path }}</code
            ><span class="ml-auto whitespace-nowrap text-muted"
              >{{ c.bytes.toLocaleString() }} B</span
            >
          </li>
        </ul>
        <div v-if="differences.length > 100" class="flex gap-2">
          <UButton size="xs" :disabled="page === 0" @click="page--">{{
            tr('上一页')
          }}</UButton><UButton
            size="xs"
            :disabled="(page + 1) * 100 >= differences.length"
            @click="page++"
            >{{ tr('下一页') }}</UButton
          >
        </div>
        <div v-if="preview.changes.length" class="flex gap-2">
          <UButton color="warning" :disabled="busy" @click="confirm">{{
            preview.direction === 'pull' ? tr('确认拉取到本机') : tr('申请上传')
          }}</UButton><UButton
            color="neutral"
            variant="ghost"
            :disabled="busy"
            @click="preview = undefined"
            >{{ tr('取消') }}</UButton
          >
        </div>
      </div>
      <div v-if="latest" class="space-y-2 border-t border-default pt-4">
        <p class="text-sm">{{ taskTitle(latest) }} · {{ taskStatus(latest.state) }}</p>
        <TaskOutput :task="latest" compact />
      </div>
    </div>
    <div
      v-else
      class="flex min-h-[115px] flex-col items-center justify-center gap-2 p-4 text-[15px] text-dimmed">
      <UIcon class="size-[23px]" name="i-tabler-folder" />
      <p>{{ tr('先选择本机目录，填写对应的服务器数据目录。') }}</p>
      <UButton size="sm" @click="emit('edit')">{{ tr('配置同步目录') }}</UButton>
    </div>
  </section>
</template>
