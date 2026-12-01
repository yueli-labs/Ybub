<script setup lang="ts">
defineProps<{ label: string }>()
</script>
<template>
  <div
    class="grid grid-cols-[64px_minmax(0,1fr)] items-baseline gap-2 border-b border-default py-2.5 last:border-0 max-[1151px]:grid-cols-[54px_minmax(0,1fr)]">
    <dt class="text-dimmed">{{ label }}</dt>
    <dd class="wrap-anywhere"><slot /></dd>
  </div>
</template>
