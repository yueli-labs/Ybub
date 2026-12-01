<script setup lang="ts">
defineProps<{ tone: string }>()
</script>
<template>
  <span
    :data-tone="tone"
    class="inline-flex items-center gap-1.25 whitespace-nowrap rounded-[5px] bg-muted px-1.5 py-0.5 text-xs text-muted data-[tone=good]:bg-selection data-[tone=good]:text-primary data-[tone=warning]:bg-caution-bg data-[tone=warning]:text-caution data-[tone=danger]:text-danger">
    <i aria-hidden="true" class="size-1.5 rounded-full bg-current" /><slot />
  </span>
</template>
