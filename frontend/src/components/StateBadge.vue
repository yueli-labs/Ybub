<script setup lang="ts">
defineProps<{ tone: string }>()
</script>
<template>
  <span
    :data-tone="tone"
    class="inline-flex items-center gap-1 whitespace-nowrap rounded-[5px] bg-muted px-1.5 py-0.5 text-xs text-muted data-[tone=good]:bg-selection data-[tone=good]:text-primary data-[tone=warning]:bg-caution-bg data-[tone=warning]:text-caution data-[tone=danger]:bg-red-50 data-[tone=danger]:text-danger dark:data-[tone=danger]:bg-red-950/50">
    <span aria-hidden="true" class="inline-grid size-3 shrink-0 place-items-center">
      <span
        v-if="tone === 'good'"
        class="size-1.75 rounded-full bg-emerald-600 ring-2 ring-emerald-600/15 dark:bg-emerald-400 dark:ring-emerald-400/20" />
      <span v-else-if="tone === 'warning'" class="size-1.5 rotate-45 bg-current" />
      <UIcon v-else-if="tone === 'danger'" name="i-tabler-alert-circle" class="size-3" />
      <span v-else class="size-1.75 rounded-full border border-current" />
    </span>
    <slot />
  </span>
</template>
