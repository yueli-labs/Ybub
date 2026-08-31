<script setup lang="ts">
import { zh_cn } from '@nuxt/ui/locale'
const ServerManagementPage = defineAsyncComponent(() => import('@/views/ServerManagementPage.vue'))
const ProjectManagerPage = defineAsyncComponent(() => import('@/views/ProjectManagerPage.vue'))
const BackupManager = defineAsyncComponent(() => import('@/views/BackupManager.vue'))
const SshTerminal = defineAsyncComponent(() => import('@/views/SshTerminal.vue'))
const CommandOutputDialog = defineAsyncComponent(
  () => import('@/components/dialogs/CommandOutputDialog.vue'),
)
const appStore = useAppStore()
const serverStore = useServerStore()
const projectStore = useProjectStore()
const terminalStore = useTerminalStore()
const dockerStore = useDockerStore()
const backupStore = useBackupStore()
const toast = useToast()
const loading = ref(true)
const initError = ref('')
const initialize = async () => {
  loading.value = true
  initError.value = ''
  try {
    await Promise.all([serverStore.init(), projectStore.init()])
  } catch (error) {
    initError.value = String(error)
    toast.add({ title: '读取本地配置失败', description: String(error), color: 'error' })
  } finally {
    loading.value = false
  }
}
onMounted(() => {
  dockerStore.init()
  backupStore.init()
  terminalStore.init()
  void initialize()
})
</script>

<template>
  <UApp :locale="zh_cn" :toaster="{ position: 'bottom-right' }">
    <div class="flex h-dvh flex-col bg-default">
      <TheHeader />
      <div class="flex min-h-0 flex-1">
        <SideBar />
        <main class="min-w-0 flex-1 overflow-auto p-6 lg:p-8">
          <UAlert
            v-if="initError"
            color="error"
            variant="soft"
            title="无法读取配置"
            :description="initError"
            :actions="[{ label: '重试', onClick: initialize }]" />
          <div v-else-if="loading" class="space-y-4" aria-label="正在加载">
            <USkeleton class="h-10 w-48" /><USkeleton class="h-48 w-full" />
          </div>
          <template v-else>
            <ServerManagementPage v-if="appStore.activeTab === 'servers'" />
            <ProjectManagerPage v-else-if="appStore.activeTab === 'projects'" />
            <BackupManager v-else-if="appStore.activeTab === 'backup'" />
            <SshTerminal v-else />
          </template>
        </main>
      </div>
    </div>
    <HostKeyDialog />
    <CommandOutputDialog
      v-if="dockerStore.showCommandOutput"
      :open="true"
      :command-output="dockerStore.commandOutput"
      @close="dockerStore.closeCommandOutput" />
  </UApp>
</template>
