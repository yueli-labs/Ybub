<script setup lang="ts">
import { recoveryAdvice } from '@/failure'
import { tr } from '@/i18n'

import { formatDate, formatCron } from '@/utils'
import type { Project, Server, PortBinding } from '@models'
import { desktop } from '@/desktop'
import { taskTitle, useTasks, activeTask, taskStatus } from '@/features/tasks/store'
import TaskOutput from '@/features/tasks/TaskOutput.vue'
import DirectorySync from './DirectorySync.vue'
import ContainerStatus from './ContainerStatus.vue'
import SnapshotList from '@/features/backups/SnapshotList.vue'
const props = defineProps<{ project: Project; server: Server }>()
const emit = defineEmits<{ edit: [directories?: boolean]; remove: [] }>()
const tasks = useTasks()
const backup = useBackupStore()
const servers = useServerStore()
const app = useAppStore()
const tab = ref('overview')
const submitting = ref(false)
const confirmStop = ref(false)
const history = computed(() => tasks.items.filter((t) => t.projectId === props.project.id))
const composeRuns = computed(() =>
  history.value.filter((t) => ['up', 'down', 'pull', 'logs', 'inspect'].includes(t.kind)),
)
const observation = computed(() => tasks.observations[props.project.id])
const busy = computed(() => submitting.value || composeRuns.value.some(activeTask))
const connected = computed(() => props.server.status === 'connected')
const latestLog = computed(() => composeRuns.value.find((t) => t.kind === 'logs' && !t.archived))
const expanded = ref<string | null | undefined>()
const selectedRun = computed(() =>
  expanded.value === undefined ? history.value[0]?.id : expanded.value,
)
const menus = computed(() => [
  [
    { label: tr('编辑项目'), icon: 'i-tabler-settings', onSelect: () => emit('edit') },
    { label: tr('添加项目'), icon: 'i-tabler-plus', onSelect: () => app.create('project') },
  ],
  [
    {
      label: tr('删除项目'),
      icon: 'i-tabler-trash',
      color: 'error' as const,
      onSelect: () => emit('remove'),
    },
  ],
])
function ports(items: PortBinding[] | null) {
  return (
    [
      ...new Set(
        (items ?? []).map((p) =>
          p.publishedPort
            ? p.publishedPort + ' → ' + p.targetPort + '/' + p.protocol
            : p.targetPort + '/' + p.protocol,
        ),
      ),
    ].join(' · ') || '—'
  )
}
async function act(action: string) {
  submitting.value = true
  try {
    const id = await tasks.start(desktop.RunCompose(props.project.id, action))
    if (id) expanded.value = id
  } finally {
    submitting.value = false
  }
}
function stopProject() {
  confirmStop.value = false
  void act('down')
}
async function reconnect() {
  try {
    await servers.connectServer(props.server.id)
  } catch {
    /* The store reports connection errors. */
  }
}
watch(
  connected,
  (ready) => {
    if (ready && !observation.value && !busy.value) void act('inspect')
  },
  { immediate: true },
)
const tabs = computed(() =>
  [
    { name: 'overview', label: tr('概览'), icon: 'i-tabler-layout-dashboard' },
    { name: 'logs', label: tr('日志'), icon: 'i-tabler-file-text' },
    { name: 'backup', label: tr('备份'), icon: 'i-tabler-database' },
    { name: 'sync', label: tr('文件同步'), icon: 'i-tabler-arrows-exchange' },
  ].filter(
    (item) =>
      !props.project.inspectOnly ||
      item.name === 'overview' ||
      item.name === 'sync' ||
      (item.name === 'backup' && props.project.databaseBackup),
  ),
)
watch(tabs, (items) => {
  if (!items.some((item) => item.name === tab.value)) tab.value = 'overview'
})
</script>
<template>
  <article class="mx-auto max-w-[1540px]">
    <header class="work-panel mb-4.5">
      <div class="flex flex-wrap items-center justify-between gap-4 px-5 py-4.5">
        <div class="flex min-w-0 flex-[1_1_280px] items-center gap-3">
          <span
            class="grid size-11 shrink-0 place-items-center rounded-[10px] border border-selection-border bg-selection text-[28px] text-primary"
            ><UIcon name="i-tabler-stack-2"
          /></span>
          <div class="min-w-0">
            <h1
              class="truncate text-[clamp(24px,2.2vw,34px)] leading-[1.2] font-[650] tracking-[-0.045em]"
              :title="project.name">
              {{ project.name }}
            </h1>
            <div class="mt-1.5 flex min-w-0 items-center gap-2.5 text-[13px] text-muted">
              <span class="flex shrink-0 items-center gap-1.25"
                ><UIcon name="i-tabler-server-2" />{{ server.name }}</span
              ><i class="h-[11px] w-px shrink-0 bg-accented"></i
              ><span
                :title="project.inspectOnly ? undefined : project.path"
                class="flex min-w-0 items-center gap-1.25"
                ><UIcon
                  class="shrink-0"
                  :name="project.inspectOnly ? 'i-tabler-eye' : 'i-tabler-folder'" /><code
                  class="font-mono tabular-nums truncate"
                  >{{
                    project.databaseBackup
                      ? tr('巡检与数据库备份')
                      : project.inspectOnly
                        ? tr('仅巡检')
                        : project.path
                  }}</code
                ></span
              >
            </div>
          </div>
        </div>
        <div class="flex flex-wrap items-center gap-1.5">
          <UButton
            size="lg"
            v-if="!connected"
            icon="i-tabler-plug-connected"
            :loading="server.status === 'connecting'"
            @click="reconnect"
            >{{ tr('连接服务器') }}</UButton
          >
          <UButton
            size="lg"
            v-else-if="!project.inspectOnly"
            icon="i-tabler-player-play"
            :disabled="busy"
            @click="act('up')"
            >{{ tr('启动') }}</UButton
          >
          <UButton
            size="lg"
            icon="i-tabler-player-stop"
            v-if="!project.inspectOnly"
            variant="outline"
            color="neutral"
            :disabled="!connected || busy"
            @click="confirmStop = true"
            >{{ tr('停止') }}</UButton
          >
          <UButton
            size="lg"
            icon="i-tabler-download"
            v-if="!project.inspectOnly"
            variant="outline"
            color="neutral"
            :disabled="!connected || busy"
            @click="act('pull')"
            >{{ tr('拉取镜像') }}</UButton
          >
          <UDropdownMenu :items="menus"
            ><UButton
              size="lg"
              icon="i-tabler-settings"
              :aria-label="tr('项目设置')"
              variant="ghost"
              color="neutral"
              ><span class="hidden xl:inline">{{ tr('项目设置') }}</span></UButton
            ></UDropdownMenu
          >
        </div>
      </div>
      <nav
        class="flex flex-wrap gap-4.5 border-t border-default bg-default px-4.5 dark:gap-1 dark:bg-muted dark:px-3 dark:py-1.5"
        :aria-label="tr('项目详情')">
        <button
          v-for="item in tabs"
          :key="item.name"
          class="flex items-center gap-1.75 border-b-2 border-transparent px-0.75 pt-2.5 pb-2.25 text-[15px] font-[550] text-muted hover:bg-default hover:text-default focus-visible:outline-2 focus-visible:outline-primary aria-[current=page]:border-primary aria-[current=page]:text-primary dark:rounded-md dark:border dark:px-2.75 dark:py-1.25 dark:aria-[current=page]:border-selection-border dark:aria-[current=page]:bg-default dark:aria-[current=page]:shadow-panel"
          :aria-current="tab === item.name ? 'page' : undefined"
          @click="tab = item.name">
          <UIcon class="size-[17px]" :name="item.icon" />{{ item.label }}
        </button>
      </nav>
    </header>
    <template v-if="tab === 'overview'">
      <div
        class="grid grid-cols-1 gap-3 min-[981px]:grid-cols-[minmax(0,1.5fr)_minmax(180px,1fr)] min-[1151px]:grid-cols-[minmax(0,1.85fr)_minmax(220px,1fr)] min-[1151px]:gap-4">
        <section class="work-panel flex flex-col">
          <PanelHeading :title="tr('容器服务')" icon="i-tabler-box"
            ><template v-if="observation" #badge
              ><span
                class="rounded border border-sky-200 bg-sky-50 px-1.25 font-mono text-xs font-[550] tabular-nums text-sky-800 dark:border-sky-800 dark:bg-sky-950 dark:text-sky-200"
                >{{ observation.containers.length }}</span
              ></template
            ><UButton
              size="xs"
              color="neutral"
              variant="ghost"
              icon="i-tabler-refresh"
              :loading="busy"
              :disabled="!connected"
              @click="act('inspect')"
              >{{ tr('检查状态') }}</UButton
            ></PanelHeading
          >
          <div v-if="observation?.containers.length" class="overflow-auto">
            <table
              class="w-full border-collapse text-left text-[13px] wrap-anywhere [&_tr>*]:px-2.75 [&_tr>*]:py-2.25 [&_tr>:first-child]:pl-4">
              <thead class="bg-muted text-xs text-dimmed">
                <tr>
                  <th
                    v-for="heading in [tr('服务 / 容器'), tr('镜像'), tr('端口'), tr('状态')]"
                    :key="heading"
                    scope="col"
                    class="text-left font-medium">
                    {{ heading }}
                  </th>
                </tr>
              </thead>
              <tbody class="divide-y divide-default border-t border-default">
                <tr v-for="c in observation.containers" :key="c.name">
                  <td>
                    <strong class="text-[15px]">{{ c.service }}</strong>
                    <small class="mt-0.75 block font-mono text-xs tabular-nums text-dimmed">
                      {{ c.name }}
                    </small>
                  </td>
                  <td class="font-mono tabular-nums">
                    {{ c.image }}
                  </td>
                  <td class="font-mono tabular-nums">
                    {{ ports(c.publishers) }}
                  </td>
                  <td>
                    <ContainerStatus :state="c.state" :health="c.health" />
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div
            v-else
            class="flex min-h-[115px] flex-col items-center justify-center gap-2 p-4 text-[15px] text-dimmed">
            <UIcon class="size-[23px]" name="i-tabler-box" />
            <p>
              {{
                busy
                  ? tr('正在读取容器状态…')
                  : observation
                    ? tr('检查时没有容器')
                    : connected
                      ? tr('尚未读取到服务状态')
                      : tr('连接服务器后可检查容器状态')
              }}
            </p>
          </div>
          <footer
            v-if="observation"
            class="mt-auto flex items-center gap-1.5 border-t border-default px-4 py-2 text-xs text-dimmed">
            <UIcon name="i-tabler-clock" />{{ tr('上次检查') }}
            {{ formatDate(observation.checkedAt) }}
          </footer>
        </section>
        <section class="work-panel">
          <PanelHeading :title="tr('项目信息')" icon="i-tabler-adjustments-horizontal"
            ><UButton
              icon="i-tabler-pencil"
              :aria-label="tr('编辑项目')"
              color="neutral"
              size="xs"
              variant="ghost"
              @click="emit('edit')"
          /></PanelHeading>
          <dl
            class="px-4 text-[13px] max-[1151px]:px-2.75 max-[981px]:grid max-[981px]:grid-cols-2 max-[981px]:gap-x-3">
            <FactRow :label="tr('服务器')">{{ server.name }}</FactRow>
            <FactRow :label="project.inspectOnly ? tr('Compose 项目名') : tr('项目目录')"
              ><span class="font-mono tabular-nums">{{
                project.inspectOnly ? project.name : project.path
              }}</span></FactRow
            >
            <FactRow :label="tr('备份来源')"
              ><span class="font-mono tabular-nums">
                {{
                  project.databaseBackup
                    ? project.databaseBackup.engine === 'postgresql'
                      ? project.databaseBackup.databases?.join('、')
                      : 'Vaultwarden · db.sqlite3'
                    : project.dataPath || tr('未配置')
                }}
              </span></FactRow
            >
            <FactRow :label="tr('最近备份')">{{ formatDate(project.lastBackup) }}</FactRow>
          </dl>
        </section>
      </div>
      <section class="work-panel mt-4.5">
        <PanelHeading :title="tr('最近操作')" icon="i-tabler-list-details"
          ><UButton
            icon="i-tabler-arrow-up-right"
            size="xs"
            variant="ghost"
            color="neutral"
            @click="app.setActiveTab('tasks')"
            >{{ tr('全部任务') }}</UButton
          ></PanelHeading
        >
        <p
          v-if="!history.length"
          class="flex min-h-[115px] flex-col items-center justify-center gap-2 p-4 text-[15px] text-dimmed">
          {{ tr('还没有项目操作记录') }}
        </p>
        <div v-else>
          <div
            class="grid w-full grid-cols-[minmax(130px,1.4fr)_minmax(90px,0.7fr)_minmax(145px,1fr)] items-center gap-3 px-4.25 text-left bg-muted py-1.75 text-xs font-medium text-dimmed">
            <span>{{ tr('操作') }}</span><span>{{ tr('结果') }}</span
            ><span>{{ tr('开始时间') }}</span>
          </div>
          <div v-for="t in history.slice(0, 6)" :key="t.id" class="border-t border-default">
            <button
              class="grid w-full grid-cols-[minmax(130px,1.4fr)_minmax(90px,0.7fr)_minmax(145px,1fr)] items-center gap-3 px-4.25 text-left group py-2.5 text-[15px] aria-expanded:shadow-current dark:aria-expanded:bg-muted"
              :aria-expanded="selectedRun === t.id"
              @click="expanded = selectedRun === t.id ? null : t.id">
              <span class="flex items-center gap-2 group-aria-expanded:text-primary"
                ><UIcon
                  :name="
                    selectedRun === t.id ? 'i-tabler-chevron-down' : 'i-tabler-chevron-right'
                  " /><strong class="font-[550]">{{ taskTitle(t) }}</strong></span
              >
              <span
                class="flex items-center gap-2 text-[13px] data-[tone=good]:text-primary data-[tone=danger]:text-danger"
                :data-tone="
                  t.state === 'success' ? 'good' : t.state === 'failed' ? 'danger' : 'quiet'
                "
                ><UIcon
                  :name="
                    t.state === 'success'
                      ? 'i-tabler-circle-check'
                      : t.state === 'failed'
                        ? 'i-tabler-alert-circle'
                        : 'i-tabler-clock'
                  " />{{ taskStatus(t.state) }}</span
              >
              <time class="font-mono text-xs tabular-nums text-muted">{{
                formatDate(t.started)
              }}</time>
            </button>
            <div v-if="selectedRun === t.id" class="pb-2.5 pl-8.5 shadow-current dark:bg-muted">
              <TaskOutput :task="t" compact />
            </div>
          </div>
        </div>
      </section>
    </template>
    <section v-else-if="tab === 'logs'" class="work-panel">
      <PanelHeading :title="tr('Compose 日志')" icon="i-tabler-terminal-2"
        ><UButton
          icon="i-tabler-refresh"
          size="sm"
          variant="outline"
          :disabled="!connected || busy"
          @click="act('logs')"
          >{{ tr('读取最近 100 行') }}</UButton
        ></PanelHeading
      >
      <TaskOutput v-if="latestLog" :task="latestLog" />
      <p
        v-else
        class="flex min-h-[115px] flex-col items-center justify-center gap-2 p-4 text-[15px] text-dimmed">
        {{ tr('读取远端日志后在这里查看输出。') }}
      </p>
    </section>
    <DirectorySync
      v-else-if="tab === 'sync'"
      :project="project"
      :server="server"
      @edit="emit('edit', true)" />
    <section v-else class="space-y-4">
      <div class="work-panel">
        <PanelHeading :title="tr('备份计划')" icon="i-tabler-calendar-clock"
          ><UButton
            icon="i-tabler-database-export"
            size="sm"
            :disabled="!connected || (!project.dataPath && !project.databaseBackup)"
            :loading="backup.active[project.id]"
            @click="backup.runBackupNow(project)"
            >{{ tr('立即备份') }}</UButton
          ></PanelHeading
        >
        <dl class="px-4 text-[13px] max-[1151px]:px-2.75">
          <FactRow :label="tr('执行计划')">
            {{
              project.enableBackup
                ? (project.backupStatus === 'running' ? tr('已启用 · ') : tr('已暂停 · ')) +
                  formatCron(project.schedule)
                : tr('手动备份')
            }}
          </FactRow>
          <FactRow v-if="project.nextBackup" :label="tr('下次运行')">{{
            formatDate(project.nextBackup)
          }}</FactRow>
        </dl>
        <p v-if="project.lastBackupError" class="p-4 text-error">
          {{ project.lastBackupError }}
          <span v-if="project.lastBackupRecovery">{{
            recoveryAdvice(project.lastBackupRecovery)
          }}</span>
        </p>
      </div>
      <SnapshotList :can-restore="!!project.databaseBackup" :project-id="project.id" />
    </section>
  </article>
  <ConfirmDeleteDialog
    v-model:open="confirmStop"
    :confirm-label="tr('停止项目')"
    icon="i-tabler-player-stop"
    :title="tr('停止 {name}？', { name: project.name })"
    :description="tr('将执行 docker compose down，移除此项目的容器和网络。')"
    @confirm="stopProject" />
</template>
