<script setup lang="ts">
import type { Server } from '@models'
import { createServerDraft } from '@/drafts'
const props = defineProps<{
  open: boolean
  mode: 'create' | 'update'
  initialData: Server | null
  saving: boolean
}>()
const emit = defineEmits<{ close: []; save: [data: Server] }>()
const form = reactive(createServerDraft())
watch(
  () => props.open,
  (open) => {
    if (open) Object.assign(form, createServerDraft(props.initialData))
    else form.password = ''
  },
  { immediate: true },
)
const valid = computed(
  () =>
    form.name.trim() &&
    form.host.trim() &&
    form.username.trim() &&
    Number.isInteger(form.port) &&
    form.port > 0 &&
    form.port <= 65535 &&
    (form.identityFile?.trim() ||
      form.password ||
      (props.mode === 'update' &&
        !props.initialData?.identityFile &&
        props.initialData?.host === form.host &&
        props.initialData?.port === form.port &&
        props.initialData?.username === form.username)),
)
function save() {
  if (valid.value && !props.saving)
    emit('save', {
      ...form,
      name: form.name.trim(),
      host: form.host.trim(),
      username: form.username.trim(),
    })
}
</script>
<template>
  <UModal
    :open="open"
    :title="mode === 'create' ? '添加服务器' : '编辑服务器'"
    description="使用密码或本机 SSH 私钥连接远程主机。"
    :dismissible="!saving"
    @update:open="
      (value: boolean) => {
        if (!value && !saving) emit('close')
      }
    ">
    <template #body>
      <form id="server-form" class="space-y-4" @submit.prevent="save">
        <UFormField label="服务器名称" required
          ><UInput v-model="form.name" autofocus placeholder="生产环境" class="w-full" required
        /></UFormField>
        <div class="grid grid-cols-[1fr_100px] gap-4">
          <UFormField label="主机地址" required
            ><UInput v-model="form.host" placeholder="192.168.1.100" class="w-full" required
          /></UFormField>
          <UFormField label="SSH 端口" required
            ><UInput
              v-model.number="form.port"
              type="number"
              :min="1"
              :max="65535"
              class="w-full"
              required
          /></UFormField>
        </div>
        <UFormField label="用户名" required
          ><UInput
            v-model="form.username"
            autocomplete="username"
            placeholder="root"
            class="w-full"
            required
        /></UFormField>
        <UFormField label="密码" description="密码存入本机系统凭据库。"
          ><UInput
            v-model="form.password"
            type="password"
            autocomplete="new-password"
            :placeholder="mode === 'update' ? '留空沿用该账户的密码' : '输入 SSH 密码'"
            class="w-full"
        /></UFormField>
        <UFormField
          label="密钥文件"
          description="本机私钥的完整路径，例如 /Users/you/.ssh/id_ed25519"
          ><UInput
            v-model="form.identityFile"
            icon="i-tabler-key"
            placeholder="/Users/you/.ssh/id_ed25519"
            class="w-full"
        /></UFormField>
      </form>
    </template>
    <template #footer
      ><div class="flex w-full justify-end gap-2">
        <UButton color="neutral" variant="outline" :disabled="saving" @click="emit('close')"
          >取消</UButton
        ><UButton type="submit" form="server-form" :disabled="!valid" :loading="saving"
          >保存</UButton
        >
      </div></template
    >
  </UModal>
</template>
