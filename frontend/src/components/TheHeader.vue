<script setup lang="ts">
import { failureText } from '@/failure'
import { tr } from '@/i18n'

import { Window } from '@wailsio/runtime'
import logo from '@/assets/ybub.svg'
const isMac = /Mac/.test(navigator.platform)
const app = useAppStore()
const tabs = computed(
  () =>
    [
      { id: 'servers', label: tr('服务器'), icon: 'i-tabler-server-2' },
      { id: 'projects', label: tr('项目'), icon: 'i-tabler-stack-2' },
      { id: 'backup', label: tr('备份'), icon: 'i-tabler-database' },
      { id: 'terminal', label: tr('终端'), icon: 'i-tabler-terminal-2' },
    ] as const,
)
const toast = useToast()
async function windowAction(action: () => Promise<unknown>) {
  try {
    await action()
  } catch (error) {
    toast.add({ title: tr('窗口操作失败'), description: failureText(error), color: 'error' })
  }
}
useEventListener(window, 'keydown', (event) => {
  if (
    event.key === ',' &&
    (isMac ? event.metaKey : event.ctrlKey) &&
    !document.querySelector('[role="dialog"]')
  ) {
    event.preventDefault()
    app.setActiveTab('settings')
  }
})
</script>

<template>
  <header
    class="flex shrink-0 items-center gap-2 border-b border-default bg-default px-4 max-[981px]:gap-1 max-[981px]:pr-2"
    :class="isMac ? 'h-13' : 'h-14'">
    <!-- AppKit draws the standard window buttons over this area. -->
    <div v-if="isMac" aria-hidden="true" class="wails-drag h-full w-16 shrink-0" />
    <div
      v-else
      class="wails-drag flex h-full w-[calc(var(--rail-width)-16px)] items-center gap-1.5 text-[21px] tracking-[-0.055em]">
      <img :src="logo" alt="" width="32" height="32" draggable="false" />
      <strong>YBub</strong>
    </div>
    <nav class="flex items-center gap-1" :aria-label="tr('主导航')">
      <button
        v-for="tab in tabs"
        :key="tab.id"
        class="flex items-center gap-2 whitespace-nowrap rounded-[7px] px-3.25 font-[550] text-muted hover:bg-muted hover:text-default aria-[current=page]:bg-selection aria-[current=page]:text-primary max-[1151px]:px-2.25 max-[981px]:gap-1.25"
        :class="isMac ? 'py-1.5 text-sm' : 'py-1.75 text-[15px]'"
        :aria-current="app.activeTab === tab.id ? 'page' : undefined"
        @click="app.setActiveTab(tab.id)">
        <UIcon class="size-[17px]" :name="tab.icon" />{{ tab.label }}
      </button>
    </nav>
    <div class="wails-drag h-full flex-1" />
    <button
      class="inline-flex items-center gap-1.75 rounded-[7px] px-3 text-sm text-muted hover:bg-muted aria-[current=page]:bg-muted"
      :class="isMac ? 'py-1.5' : 'py-1.75'"
      :aria-current="app.activeTab === 'settings' ? 'page' : undefined"
      @click="app.setActiveTab('settings')">
      <UIcon name="i-tabler-settings" />{{ tr('设置') }}
    </button>
    <template v-if="!isMac">
      <USeparator orientation="vertical" class="h-5" />
      <UButton
        icon="i-tabler-minus"
        color="neutral"
        variant="ghost"
        :aria-label="tr('最小化')"
        @click="windowAction(() => Window.Minimise())" />
      <UButton
        icon="i-tabler-maximize"
        color="neutral"
        variant="ghost"
        :aria-label="tr('最大化或还原')"
        @click="windowAction(() => Window.ToggleMaximise())" />
      <UButton
        icon="i-tabler-x"
        color="error"
        variant="ghost"
        :aria-label="tr('收起窗口')"
        @click="windowAction(() => Window.Close())" />
    </template>
  </header>
</template>
