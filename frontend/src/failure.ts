import { locale } from '@/i18n'
import type { Recovery } from '@models'

export function recoveryAdvice(recovery: Recovery) {
  return locale.value === 'en' ? recovery.en : recovery.zh
}

export function failureText(error: unknown) {
  const detail = error instanceof Error ? error.message : String(error)
  const cause = error instanceof Error ? error.cause : undefined
  if (
    typeof cause === 'object' &&
    cause !== null &&
    'code' in cause &&
    'en' in cause &&
    'zh' in cause &&
    typeof cause.code === 'string' &&
    typeof cause.zh === 'string' &&
    typeof cause.en === 'string'
  ) {
    return `[${cause.code}] ${detail}\n${recoveryAdvice({ code: cause.code, en: cause.en, zh: cause.zh })}`
  }
  return detail
}
