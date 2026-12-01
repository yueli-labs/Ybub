<script setup lang="ts">
defineProps<{ title: string; icon: string }>()
</script>
<template>
  <header
    class="flex min-h-12 items-center justify-between gap-2 border-b border-default px-4 py-2">
    <h2 class="flex items-center gap-2 text-base font-[650] text-highlighted">
      <UIcon :name="icon" class="text-muted" />{{ title }}<slot name="badge" />
    </h2>
    <slot />
  </header>
</template>
