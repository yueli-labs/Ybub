<script setup lang="ts">
const props = defineProps<{ state: string; health: string }>()
const lifecycle: Record<string, string> = {
  created: '已创建',
  exited: '已退出',
  paused: '已暂停',
  restarting: '重启中',
  removing: '移除中',
  dead: '异常',
}
const checks: Record<string, { label: string; tone: string; detail: string }> = {
  healthy: { label: '运行中', tone: 'good', detail: '健康检查已通过' },
  starting: { label: '健康检查中', tone: 'warning', detail: '容器运行中，正在等待健康检查结果' },
  unhealthy: { label: '健康异常', tone: 'danger', detail: '容器运行中，健康检查未通过' },
}
const status = computed(() => {
  if (props.state === 'running') {
    return (
      checks[props.health] ?? {
        label: '运行中',
        tone: 'quiet',
        detail:
          props.health && props.health !== 'none' ? props.health : 'Docker 未报告健康检查结果',
      }
    )
  }
  return {
    label: lifecycle[props.state] || props.state || '未知',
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
