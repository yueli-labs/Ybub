export type TabType = 'servers' | 'projects' | 'backup' | 'terminal' | 'tasks' | 'settings'

export const useAppStore = defineStore('app', () => {
  const theme = useColorMode({ initialValue: 'dark', emitAuto: true })
  const activeTab = ref<TabType>('projects')
  const createTarget = ref<'server' | 'project' | null>(null)
  function create(kind: 'server' | 'project') {
    activeTab.value = kind === 'server' ? 'servers' : 'projects'
    createTarget.value = kind
  }
  const setActiveTab = (tab: TabType) => {
    activeTab.value = tab
  }
  return { theme, activeTab, setActiveTab, createTarget, create }
})
