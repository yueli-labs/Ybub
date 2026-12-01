<script setup lang="ts">
import { tr } from '@/i18n'

const props = defineProps<{ state: string; health: string }>()
const lifecycle = computed<Record<string, string>>(() => ({
  created: tr('已创建'),
  exited: tr('已退出'),
  paused: tr('已暂停'),
  restarting: tr('重启中'),
  removing: tr('移除中'),
  dead: tr('异常'),
}))
const checks = computed<Record<string, { label: string; tone: string; detail: string }>>(() => ({
  healthy: { label: tr('运行中'), tone: 'good', detail: tr('健康检查已通过') },
  starting: {
    label: tr('健康检查中'),
    tone: 'warning',
    detail: tr('容器运行中，正在等待健康检查结果'),
  },
  unhealthy: { label: tr('健康异常'), tone: 'danger', detail: tr('容器运行中，健康检查未通过') },
}))
const status = computed(() => {
  if (props.state === 'running') {
    return (
      checks.value[props.health] ?? {
        label: tr('运行中'),
        tone: 'quiet',
        detail:
          props.health && props.health !== 'none' ? props.health : tr('Docker 未报告健康检查结果'),
      }
    )
  }
  return {
    label: lifecycle.value[props.state] || props.state || tr('未知'),
    tone: props.state === 'dead' ? 'danger' : props.state === 'restarting' ? 'warning' : 'quiet',
    detail: '',
  }
})
</script>

<template>
  <StateBadge :tone="status.tone" :title="status.detail || undefined">
    {{ status.label }}<span v-if="status.detail" class="sr-only">，{{ status.detail }}</span>
  </StateBadge>
</template>
