<script setup lang="ts">
import type { DockerOutput } from '@/types'
import { renderOutput } from '@/utils'
defineProps<{ open: boolean; commandOutput: DockerOutput }>()
defineEmits<{ close: [] }>()
</script>
<template>
  <UModal
    :open="open"
    title="命令执行结果"
    :description="
      commandOutput.status === 'working'
        ? '正在执行远程命令…'
        : commandOutput.status === 'error'
          ? '执行失败'
          : '命令已完成'
    "
    :ui="{ content: 'sm:max-w-3xl' }"
    @update:open="
      (value: boolean) => {
        if (!value) $emit('close')
      }
    ">
    <template #body
      ><div
        class="max-h-[60vh] overflow-auto rounded-lg bg-slate-950 p-4 font-mono text-sm text-slate-200">
        <div class="mb-3 break-all text-teal-400">$ {{ commandOutput.command }}</div>
        <div
          v-for="(line, index) in commandOutput.outputs"
          :key="index"
          class="whitespace-pre-wrap break-all"
          v-html="renderOutput(line)" />
        <UIcon
          v-if="commandOutput.status === 'working'"
          name="i-tabler-loader-2"
          class="mt-3 size-4 animate-spin" /></div
    ></template>
    <template #footer
      ><UButton color="neutral" variant="outline" @click="$emit('close')">关闭</UButton></template
    >
  </UModal>
</template>
