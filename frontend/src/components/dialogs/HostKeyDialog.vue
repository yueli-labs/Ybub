<script setup lang="ts">
import { tr } from '@/i18n'

const trust = useHostKeyStore()
</script>
<template>
  <UModal
    :open="!!trust.current"
    :title="tr('确认 SSH 主机指纹')"
    :description="tr('请通过服务器控制台或管理员提供的可信渠道核对指纹。确认前不会发送登录凭据。')"
    :dismissible="!trust.confirming"
    @update:open="
      (open: boolean) => {
        if (!open) trust.reject()
      }
    ">
    <template #body>
      <div v-if="trust.current" class="space-y-4">
        <p class="font-medium">
          {{ trust.current.server.name }} · {{ trust.current.info.host }}:{{
            trust.current.info.port
          }}
        </p>
        <p class="text-sm text-muted">{{ tr('算法：') }}{{ trust.current.info.algorithm }}</p>
        <code class="block break-all rounded bg-elevated p-3 text-sm select-text">{{
          trust.current.info.fingerprint
        }}</code>
        <UAlert
          color="warning"
          :title="tr('仅在指纹一致时信任')"
          :description="
            tr('首次连接不能仅凭网络返回的指纹判断服务器身份；已知主机密钥变化会被直接拒绝。')
          " />
        <UAlert
          v-if="trust.error"
          color="error"
          :title="tr('无法信任此主机')"
          :description="trust.error" />
      </div>
    </template>
    <template #footer>
      <div class="flex w-full justify-end gap-2">
        <UButton
          color="neutral"
          variant="outline"
          :disabled="trust.confirming"
          @click="trust.reject"
          >{{ tr('取消连接') }}</UButton
        >
        <UButton :loading="trust.confirming" @click="trust.confirm">{{
          tr('已核对，信任并连接')
        }}</UButton>
      </div>
    </template>
  </UModal>
</template>
