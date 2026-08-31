<script setup lang="ts">
import { Window } from '@wailsio/runtime'
const isMac = /Mac/.test(navigator.platform)
const isDark = useDark()
const isAlwaysOnTop = ref(false)
const toast = useToast()
async function windowAction(action: () => Promise<unknown>) {
  try {
    await action()
  } catch (error) {
    toast.add({ title: '窗口操作失败', description: String(error), color: 'error' })
  }
}
async function toggleAlwaysOnTop() {
  await windowAction(async () => {
    await Window.SetAlwaysOnTop(!isAlwaysOnTop.value)
    isAlwaysOnTop.value = !isAlwaysOnTop.value
  })
}
</script>

<template>
  <header
    class="flex h-14 shrink-0 items-center gap-3 border-b border-default px-4"
    :class="{ 'pl-24': isMac }">
    <div class="flex items-center gap-2 font-semibold tracking-tight">
      <UIcon name="i-tabler-brand-docker" class="size-7 text-primary" />YBub
      <UBadge color="neutral" variant="subtle" size="sm">Workspace</UBadge>
    </div>
    <div class="wails-drag h-full flex-1" />
    <UTooltip :text="isDark ? '切换浅色主题' : '切换深色主题'">
      <UButton
        :icon="isDark ? 'i-tabler-sun' : 'i-tabler-moon'"
        color="neutral"
        variant="ghost"
        aria-label="切换主题"
        @click="isDark = !isDark" />
    </UTooltip>
    <UButton
      :icon="isAlwaysOnTop ? 'i-tabler-pinned-off' : 'i-tabler-pin'"
      :color="isAlwaysOnTop ? 'primary' : 'neutral'"
      variant="ghost"
      :aria-label="isAlwaysOnTop ? '取消置顶' : '窗口置顶'"
      @click="toggleAlwaysOnTop" />
    <template v-if="!isMac">
      <USeparator orientation="vertical" class="h-5" />
      <UButton
        icon="i-tabler-minus"
        color="neutral"
        variant="ghost"
        aria-label="最小化"
        @click="windowAction(() => Window.Minimise())" />
      <UButton
        icon="i-tabler-maximize"
        color="neutral"
        variant="ghost"
        aria-label="最大化或还原"
        @click="windowAction(() => Window.ToggleMaximise())" />
      <UButton
        icon="i-tabler-x"
        color="error"
        variant="ghost"
        aria-label="隐藏到托盘"
        @click="windowAction(() => Window.Hide())" />
    </template>
  </header>
</template>
