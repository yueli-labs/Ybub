<script setup lang="ts">
defineProps<{
  title: string
  description: string
  loading?: boolean
  confirmLabel?: string
  icon?: string
}>()
const open = defineModel<boolean>('open', { required: true })
defineEmits<{ confirm: [] }>()
</script>
<template>
  <UModal v-model:open="open" :title="title" :description="description" :dismissible="!loading">
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="outline" :disabled="loading" @click="open = false"
          >取消</UButton
        >
        <UButton
          color="error"
          :icon="icon ?? 'i-tabler-trash'"
          :loading="loading"
          @click="$emit('confirm')"
          >{{ confirmLabel ?? '确认删除' }}</UButton
        >
      </div>
    </template>
  </UModal>
</template>
