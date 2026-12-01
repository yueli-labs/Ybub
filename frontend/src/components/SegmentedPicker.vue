<script setup lang="ts" generic="T extends string">
defineProps<{ options: readonly { value: T; label: string; icon?: string }[] }>()
const model = defineModel<T>({ required: true })
</script>
<template>
  <div
    role="group"
    class="inline-flex items-center gap-0.5 rounded-lg border border-default bg-muted p-0.75">
    <button
      v-for="option in options"
      :key="option.value"
      type="button"
      :aria-pressed="model === option.value"
      @click="model = option.value"
      class="inline-flex items-center gap-1.75 rounded-[5px] px-2.25 py-1.25 text-[13px] text-muted aria-pressed:bg-selection aria-pressed:text-primary aria-pressed:inset-ring aria-pressed:inset-ring-selection-border">
      <UIcon v-if="option.icon" :name="option.icon" />{{ option.label }}
    </button>
  </div>
</template>
