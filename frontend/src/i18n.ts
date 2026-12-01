import { computed } from 'vue'
import { usePreferredLanguages, useStorage } from '@vueuse/core'
import { english } from './en'

export const language = useStorage<'system' | 'zh-CN' | 'en'>('ybub-language', 'system')
const preferred = usePreferredLanguages()
export const locale = computed(() => {
  if (language.value === 'en' || language.value === 'zh-CN') return language.value
  const match = preferred.value.find((value) => /^(zh|en)(-|$)/i.test(value))
  return match?.toLowerCase().startsWith('zh') ? 'zh-CN' : 'en'
})

export type Message = keyof typeof english
export function tr(source: Message, fields?: Record<string, unknown>): string {
  const message = locale.value === 'en' ? english[source] : source
  return fields ? message.replace(/\{(\w+)\}/g, (_, name: string) => String(fields[name])) : message
}

// Only call this for labels produced by YBub. Shell output and user-entered names are opaque.
export function serviceLabel(label: string): string {
  return Object.hasOwn(english, label) ? tr(label as Message) : label
}
