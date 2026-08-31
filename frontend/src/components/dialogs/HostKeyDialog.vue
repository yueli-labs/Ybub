<script setup lang="ts">
const trust = useHostKeyStore()
</script>
<template>
  <UModal
    :open="!!trust.current"
    title="确认 SSH 主机指纹"
    description="请通过服务器控制台或管理员提供的可信渠道核对指纹。确认前不会发送登录凭据。"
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
        <p class="text-sm text-muted">算法：{{ trust.current.info.algorithm }}</p>
        <code class="block break-all rounded bg-elevated p-3 text-sm select-text">{{
          trust.current.info.fingerprint
        }}</code>
        <UAlert
          color="warning"
          title="仅在指纹一致时信任"
          description="首次连接不能仅凭网络返回的指纹判断服务器身份；已知主机密钥变化会被直接拒绝。" />
        <UAlert
          v-if="trust.error"
          color="error"
          title="无法信任此主机"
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
          >取消连接</UButton
        >
        <UButton :loading="trust.confirming" @click="trust.confirm">已核对，信任并连接</UButton>
      </div>
    </template>
  </UModal>
</template>
