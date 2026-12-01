<script setup lang="ts">
import { failureText } from '@/failure'
import { language, tr } from '@/i18n'

import PreferenceRow from './PreferenceRow.vue'
import { Application } from '@wailsio/runtime'
import { Preferences } from '@/desktop'
import McpSettings from './McpSettings.vue'

const app = useAppStore()
const languages = computed(
  () =>
    [
      { value: 'system', label: tr('跟随系统') },
      { value: 'zh-CN', label: '简体中文' },
      { value: 'en', label: 'English' },
    ] as const,
)
const mac = /Mac/.test(navigator.platform)
const themes = computed(
  () =>
    [
      { value: 'auto', label: tr('跟随系统'), icon: 'i-tabler-device-desktop' },
      { value: 'light', label: tr('浅色'), icon: 'i-tabler-sun' },
      { value: 'dark', label: tr('深色'), icon: 'i-tabler-moon' },
    ] as const,
)
type WindowPrefs = Awaited<ReturnType<typeof Preferences.WindowPreferences>>
const prefs = shallowRef<WindowPrefs>()
const login = ref<boolean>()
const saving = ref('')
const windowError = ref('')
const loginError = ref('')
let read = 0

async function refresh() {
  if (saving.value) return
  const request = ++read
  const [windowState, startup] = await Promise.allSettled([
    Preferences.WindowPreferences(),
    Preferences.LoginEnabled(),
  ])
  if (request !== read) return
  if (windowState.status === 'fulfilled') {
    prefs.value = windowState.value
    windowError.value = ''
  } else {
    prefs.value = undefined
    windowError.value = failureText(windowState.reason)
  }
  if (startup.status === 'fulfilled') {
    login.value = startup.value
    loginError.value = ''
  } else {
    login.value = undefined
    loginError.value = failureText(startup.reason)
  }
}
onMounted(refresh)
useEventListener(window, 'focus', refresh)
async function setWindow(key: keyof WindowPrefs, value: boolean) {
  if (!prefs.value || saving.value) return
  ++read
  saving.value = key
  windowError.value = ''
  const next = { ...prefs.value, [key]: value }
  try {
    await Preferences.SetWindowPreferences(next)
    prefs.value = next
  } catch (e) {
    windowError.value = failureText(e)
  } finally {
    saving.value = ''
  }
}
async function setLogin(value: boolean) {
  if (saving.value) return
  ++read
  saving.value = 'login'
  loginError.value = ''
  try {
    await Preferences.SetLoginEnabled(value)
    login.value = value
  } catch (e) {
    loginError.value = failureText(e)
    try {
      login.value = await Preferences.LoginEnabled()
    } catch {
      login.value = undefined
    }
  } finally {
    saving.value = ''
  }
}
</script>

<template>
  <article class="mx-auto grid max-w-[780px] gap-4.5">
    <header class="flex items-center justify-between gap-4">
      <h1 class="text-2xl font-semibold tracking-tight text-highlighted">{{ tr('设置') }}</h1>
    </header>
    <section class="work-panel">
      <PanelHeading :title="tr('外观')" icon="i-tabler-palette" class="bg-muted" />
      <div class="flex items-center justify-between gap-4 px-5 py-4 text-[15px]">
        <span id="theme-label">{{ tr('界面主题') }}</span>
        <SegmentedPicker v-model="app.theme" :options="themes" aria-labelledby="theme-label" />
      </div>
      <div
        class="flex flex-wrap items-center justify-between gap-4 border-t border-default px-5 py-4 text-[15px]">
        <span id="language-label">{{ tr('界面语言') }}</span>
        <SegmentedPicker v-model="language" :options="languages" aria-labelledby="language-label" />
      </div>
    </section>
    <McpSettings />
    <section class="work-panel">
      <PanelHeading :title="tr('窗口与启动')" icon="i-tabler-app-window" class="bg-muted" />
      <PreferenceRow
        control="keep-on-top"
        :label="tr('窗口置顶')"
        :description="tr('将 YBub 保持在其他窗口前面。')"
        ><USwitch
          id="keep-on-top"
          :aria-label="tr('窗口置顶')"
          :model-value="prefs?.alwaysOnTop ?? false"
          :disabled="!prefs || !!saving"
          @update:model-value="setWindow('alwaysOnTop', $event)"
      /></PreferenceRow>
      <PreferenceRow
        control="show-tray"
        :label="mac ? tr('显示菜单栏图标') : tr('显示系统托盘图标')"
        :description="
          mac
            ? tr('可从菜单栏打开工作台或退出应用。')
            : tr('隐藏图标后，收起窗口会最小化到任务栏。')
        "
        class="border-t border-default"
        ><USwitch
          id="show-tray"
          :aria-label="mac ? tr('显示菜单栏图标') : tr('显示系统托盘图标')"
          :model-value="prefs?.trayVisible ?? false"
          :disabled="!prefs || !!saving"
          @update:model-value="setWindow('trayVisible', $event)"
      /></PreferenceRow>
      <div v-if="windowError" role="alert" class="px-5 pb-3 text-[13px] text-danger">
        {{ windowError }}
        <UButton size="xs" variant="ghost" @click="refresh">{{ tr('重新读取') }}</UButton>
      </div>
      <PreferenceRow
        control="login-launch"
        :label="tr('登录时自动启动')"
        :description="tr('登录系统账户后自动打开 YBub。')"
        class="border-t border-default"
        ><USwitch
          id="login-launch"
          :aria-label="tr('登录时自动启动')"
          :model-value="login ?? false"
          :disabled="login === undefined || !!saving"
          @update:model-value="setLogin"
      /></PreferenceRow>
      <div v-if="loginError" role="alert" class="px-5 pb-3 text-[13px] text-danger">
        {{ loginError }}
        <UButton size="xs" variant="ghost" @click="refresh">{{ tr('重新读取') }}</UButton>
      </div>
    </section>
    <section class="work-panel">
      <button
        class="flex w-full items-center justify-between gap-4 px-5 py-4 text-left text-[15px] hover:bg-muted"
        @click="app.setActiveTab('tasks')">
        <span class="flex items-center gap-2"
          ><UIcon name="i-tabler-list-details" />{{ tr('任务记录') }}</span
        ><UIcon name="i-tabler-chevron-right" />
      </button>
    </section>
    <UButton
      v-if="!mac && prefs && !prefs.trayVisible"
      class="justify-self-start"
      color="neutral"
      variant="outline"
      icon="i-tabler-power"
      @click="Application.Quit()"
      >{{ tr('退出 YBub') }}</UButton
    >
  </article>
</template>
