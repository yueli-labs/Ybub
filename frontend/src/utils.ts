import { locale, tr } from '@/i18n'
import { CronExpressionParser } from 'cron-parser'
import cronstrue from 'cronstrue'
import 'cronstrue/locales/zh_CN'

export function formatDate(value?: string | Date | null): string {
  if (!value) return tr('尚无记录')
  const date = new Date(value)
  return Number.isNaN(date.getTime())
    ? tr('尚无记录')
    : date.toLocaleString(locale.value, { hour12: false })
}

export function validateSchedule(value: string): string | undefined {
  if (value.trim().split(/\s+/).length !== 5) return tr('请输入五段 Cron 表达式')
  try {
    CronExpressionParser.parse(value)
  } catch {
    return tr('Cron 表达式无效')
  }
}

export function randomID(): string {
  return crypto.randomUUID()
}

export function formatCron(expr: string): string {
  try {
    return cronstrue.toString(expr, { locale: locale.value === 'en' ? 'en' : 'zh_CN' })
  } catch {
    return expr || tr('未设置')
  }
}
