<script setup lang="ts">
import { failureText } from '@/failure'
import { locale, tr } from '@/i18n'

import { useTasks } from '@/features/tasks/store'
import '../bindings/events'
import { Preferences } from '@/desktop'
import { en, zh_cn } from '@nuxt/ui/locale'
const ServerManagementPage = defineAsyncComponent(
  () => import('@/features/servers/ServerManagementPage.vue'),
)
const ProjectManagerPage = defineAsyncComponent(
  () => import('@/features/projects/ProjectManagerPage.vue'),
)
const BackupManager = defineAsyncComponent(() => import('@/features/backups/BackupManager.vue'))
const SshTerminal = defineAsyncComponent(() => import('@/features/terminal/SshTerminal.vue'))
const appStore = useAppStore()
const serverStore = useServerStore()
const projectStore = useProjectStore()
const tasks = useTasks()
const SettingsPage = defineAsyncComponent(() => import('@/features/settings/SettingsPage.vue'))
const TaskPage = defineAsyncComponent(() => import('@/features/tasks/TaskPage.vue'))
const toast = useToast()
const documentArea = useTemplateRef<HTMLElement>('documentArea')
const loading = ref(true)
const initError = ref('')
watch(
  locale,
  (value) => {
    document.documentElement.lang = value
    void Preferences.SetMenuLanguage(value).catch((error) => {
      toast.add({
        title: tr('无法切换系统菜单语言'),
        description: failureText(error),
        color: 'error',
      })
    })
  },
  { immediate: true },
)
const initialize = async () => {
  loading.value = true
  initError.value = ''
  try {
    await Promise.all([serverStore.init(), projectStore.init()])
    if (!serverStore.servers.length && appStore.activeTab === 'projects')
      appStore.setActiveTab('servers')
  } catch (error) {
    initError.value = failureText(error)
    toast.add({ title: tr('读取本地配置失败'), description: failureText(error), color: 'error' })
  } finally {
    loading.value = false
  }
}
onMounted(() => {
  documentArea.value?.focus({ preventScroll: true })
  void tasks.refresh()
  void initialize()
})
</script>

<template>
  <UApp :locale="locale === 'en' ? en : zh_cn" :toaster="{ position: 'bottom-right' }">
    <div
      class="flex h-dvh flex-col bg-default [--rail-width:252px] max-[1151px]:[--rail-width:212px]">
      <TheHeader />
      <div class="flex min-h-0 flex-1">
        <SideBar />
        <main
          ref="documentArea"
          tabindex="-1"
          class="min-w-0 flex-1 overflow-auto bg-canvas px-[clamp(20px,2.4vw,40px)] pt-7 pb-9 outline-none max-[1151px]:px-4.5 max-[1151px]:py-5.5">
          <UAlert
            v-if="initError"
            color="error"
            variant="soft"
            :title="tr('无法读取配置')"
            :description="initError"
            :actions="[{ label: tr('重试'), onClick: initialize }]" />
          <div v-else-if="loading" class="space-y-4" :aria-label="tr('正在加载')">
            <USkeleton class="h-10 w-48" /><USkeleton class="h-48 w-full" />
          </div>
          <template v-else>
            <ServerManagementPage v-if="appStore.activeTab === 'servers'" />
            <ProjectManagerPage v-else-if="appStore.activeTab === 'projects'" />
            <BackupManager v-else-if="appStore.activeTab === 'backup'" />
            <TaskPage v-else-if="appStore.activeTab === 'tasks'" />
            <SettingsPage v-else-if="appStore.activeTab === 'settings'" />
            <SshTerminal v-else />
          </template>
        </main>
      </div>
    </div>
    <HostKeyDialog />
  </UApp>
</template>
