<script setup lang="ts">
import { failureText } from '@/failure'
import { tr } from '@/i18n'

import type { RestoreTarget, Snapshot } from '@models'
import { desktop } from '@/desktop'
import { useTasks } from '@/features/tasks/store'
import { formatDate } from '@/utils'
const props = defineProps<{ projectId: string; snapshot: Snapshot }>()
const emit = defineEmits<{ close: [] }>()
const tasks = useTasks()
const targets = shallowRef<RestoreTarget[]>([])
const selected = ref(''),
  error = ref(''),
  loading = ref(true),
  submitting = ref(false)
const choice = computed(() => targets.value.find((t) => t.database === selected.value))
onMounted(async () => {
  try {
    targets.value = await desktop.RestoreTargets(props.projectId, props.snapshot.id!)
    if (targets.value.length === 1) selected.value = targets.value[0]!.database
  } catch (e) {
    error.value = failureText(e)
  } finally {
    loading.value = false
  }
})
async function restore() {
  const t = choice.value
  if (!t || submitting.value) return
  submitting.value = true
  try {
    if (
      await tasks.start(
        desktop.RestoreDatabase(props.projectId, props.snapshot.id!, t.database, t.digest),
      )
    )
      emit('close')
  } finally {
    submitting.value = false
  }
}
</script>
<template>
  <UModal
    open
    :title="tr('回滚数据库')"
    :description="tr('来源快照 · ') + formatDate(snapshot.completedAt)"
    :dismissible="!submitting"
    @update:open="
      (v: boolean) => {
        if (!v && !submitting) emit('close')
      }
    ">
    <template #body
      ><div class="space-y-4">
        <p v-if="error" role="alert" class="text-error">{{ error }}</p>
        <p v-else-if="loading">{{ tr('正在核对归档…') }}</p>
        <p v-else-if="!targets.length">{{ tr('此快照没有与当前备份范围匹配的数据库。') }}</p>
        <UFormField v-else :label="tr('目标数据库')"
          ><USelect
            v-model="selected"
            :items="targets.map((t) => t.database)"
            :placeholder="tr('选择要覆盖的数据库')"
            class="w-full"
        /></UFormField>
        <div v-if="choice" class="space-y-2">
          <p class="font-medium">{{ choice.target }}</p>
          <p class="font-mono text-sm break-all">{{ choice.archive }}</p>
          <p class="text-sm text-muted">
            {{ tr('请先暂停业务写入。YBub 会先备份当前项目，再恢复选中的数据库。') }}
          </p>
          <p class="text-sm text-muted">
            {{
              choice.database === 'db.sqlite3'
                ? tr('SQLite 将在写事务中替换目标数据库内容。')
                : tr(
                    'PostgreSQL 在单个事务内重建快照中的对象。后来新建的对象可能保留；遇到依赖冲突会撤销本次事务。',
                  )
            }}
          </p>
        </div>
      </div></template
    >
    <template #footer
      ><div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="outline" :disabled="submitting" @click="emit('close')">{{
          tr('取消')
        }}</UButton><UButton
          color="error"
          :disabled="!choice"
          :loading="submitting"
          @click="restore"
          >{{ tr('确认回滚') }}</UButton
        >
      </div></template
    >
  </UModal>
</template>
