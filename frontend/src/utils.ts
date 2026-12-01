import { CronExpressionParser } from 'cron-parser'
import cronstrue from 'cronstrue'
import 'cronstrue/locales/zh_CN'

export function formatDate(value?: string | Date | null): string {
  if (!value) return '尚无记录'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '尚无记录' : date.toLocaleString('zh-CN', { hour12: false })
}

export function validateSchedule(value: string): string | undefined {
  if (value.trim().split(/\s+/).length !== 5) return '请输入五段 Cron 表达式'
  try {
    CronExpressionParser.parse(value)
  } catch {
    return 'Cron 表达式无效'
  }
}

export function randomID(): string {
  return crypto.randomUUID()
}

export function formatCron(expr: string): string {
  try {
    return cronstrue.toString(expr, { locale: 'zh_CN' })
  } catch {
    return expr || '未设置'
  }
}
