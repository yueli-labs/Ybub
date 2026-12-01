import { failureText } from '@/failure'
import { tr } from '@/i18n'
import { desktop } from '@/desktop'
import type { HostKeyInfo, Server } from '@models'

type Confirmation = {
  server: Server
  info: HostKeyInfo
  resolve: () => void
  reject: (error: Error) => void
}
export const useHostKeyStore = defineStore('hostKeys', () => {
  const requests = shallowRef<Confirmation[]>([])
  const current = computed(() => requests.value[0])
  const confirming = ref(false)
  const error = ref('')
  function request(server: Server, info: HostKeyInfo) {
    return new Promise<void>((resolve, reject) => {
      requests.value = [...requests.value, { server: { ...server }, info, resolve, reject }]
    })
  }
  function remove(item: Confirmation) {
    requests.value = requests.value.filter((request) => request !== item)
  }
  function reject() {
    if (confirming.value || !current.value) return
    const item = current.value
    item.reject(new Error(tr('已取消主机指纹确认')))
    remove(item)
    error.value = ''
  }
  function cancelServer(serverId: string) {
    const cancelled = requests.value.filter((item) => item.server.id === serverId)
    for (const item of cancelled) item.reject(new Error(tr('服务器配置已变化或连接已取消')))
    requests.value = requests.value.filter((item) => item.server.id !== serverId)
    if (cancelled.length) error.value = ''
  }
  async function confirm() {
    const item = current.value
    if (!item || confirming.value) return
    confirming.value = true
    error.value = ''
    try {
      await desktop.ConfirmHostKey(item.server.id, item.info)
      remove(item)
      item.resolve()
    } catch (cause) {
      if (requests.value.includes(item)) error.value = failureText(cause)
    } finally {
      confirming.value = false
    }
  }
  return { current, confirming, error, request, reject, cancelServer, confirm }
})
