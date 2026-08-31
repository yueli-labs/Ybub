export type TabType = 'servers' | 'projects' | 'backup' | 'terminal'

export const useAppStore = defineStore('app', () => {
  const activeTab = ref<TabType>('servers')
  const setActiveTab = (tab: TabType) => {
    activeTab.value = tab
  }
  return { activeTab, setActiveTab }
})
