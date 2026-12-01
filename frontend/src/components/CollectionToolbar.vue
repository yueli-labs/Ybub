<script setup lang="ts">
import { tr } from '@/i18n'

defineProps<{ placeholder: string }>()
const search = defineModel<string>('search', { required: true })
const view = defineModel<'grid' | 'list'>('view', { required: true })
</script>
<template>
  <div class="flex items-center gap-3">
    <UInput
      v-model="search"
      icon="i-tabler-search"
      :placeholder="placeholder"
      :aria-label="placeholder"
      class="flex-1"
      :ui="{ trailing: 'pe-1' }">
      <template v-if="search" #trailing
        ><UButton
          icon="i-tabler-x"
          size="xs"
          color="neutral"
          variant="ghost"
          :aria-label="tr('清除搜索')"
          @click="search = ''"
      /></template>
    </UInput>
    <UFieldGroup>
      <UButton
        icon="i-tabler-layout-grid"
        :color="view === 'grid' ? 'primary' : 'neutral'"
        variant="subtle"
        :aria-label="tr('网格视图')"
        :aria-pressed="view === 'grid'"
        @click="view = 'grid'" />
      <UButton
        icon="i-tabler-list"
        :color="view === 'list' ? 'primary' : 'neutral'"
        variant="subtle"
        :aria-label="tr('列表视图')"
        :aria-pressed="view === 'list'"
        @click="view = 'list'" />
    </UFieldGroup>
  </div>
</template>
