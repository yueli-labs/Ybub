<script setup lang="ts">
defineProps<{ label: string; control: string; description?: string }>()
</script>
<template>
  <div class="flex items-center justify-between gap-4 px-5 py-4 text-[15px]">
    <div>
      <label :for="control">{{ label }}</label>
      <p v-if="description" class="mt-0.75 text-[13px] text-muted">{{ description }}</p>
    </div>
    <slot />
  </div>
</template>
