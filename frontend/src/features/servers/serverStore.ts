import { failureText } from '@/failure'
import { tr } from '@/i18n'
import { desktop } from '@/desktop'
import type { ServerFormData } from '@/types/server'
import { ServerStatus, type Server } from '@models'
import { useHostKeyStore } from './hostKeyStore'

export const useServerStore = defineStore('server', () => {
  const toast = useToast()
  const trust = useHostKeyStore()
  const attempts = new Map<string, number>()
  // 状态
  const servers = ref<Server[]>([])
  const currentServerId = ref('')

  // 计算属性
  const currentServer = computed(() => servers.value.find((s) => s.id === currentServerId.value))

  const connectedServers = computed(() => servers.value.filter((s) => s.status === 'connected'))

  // 初始化
  const init = async () => {
    servers.value = (await desktop.ListServers()) ?? []
    // 默认选中第一个服务器
    if (servers.value.length > 0 && !currentServerId.value) {
      currentServerId.value = servers.value[0].id
    }

    if (currentServer.value)
      void connectServer(currentServer.value.id, false).catch(() => {
        /* Connection errors are reported by the store. */
      })
  }

  // 设置当前服务器
  const setCurrentServer = (serverId: string) => {
    currentServerId.value = serverId
  }

  const updateServer = async (id: string, server: ServerFormData) => {
    try {
      await desktop.UpdateServer(id, server as Server)
      trust.cancelServer(id)
      const existing = servers.value.find((item) => item.id === id)
      if (existing) Object.assign(existing, server, { password: undefined })
      currentServerId.value = id
      void connectServer(id).catch(() => {
        /* Saved config remains editable when offline. */
      })
      return existing
    } catch (error) {
      toast.add({ color: 'error', title: tr('更新服务器失败'), description: failureText(error) })
      throw error
    }
  }

  // 连接服务器
  const connectServer = async (id: string, announce = true) => {
    const server = servers.value.find((s) => s.id === id)
    if (!server) return

    const attempt = (attempts.get(id) ?? 0) + 1
    attempts.set(id, attempt)
    const snapshot = { ...server }
    server.status = ServerStatus.ServerStatusConnecting
    try {
      const info = await desktop.InspectHostKey(id)
      if (attempts.get(id) !== attempt) return
      if (info.status === 'changed')
        throw new Error(
          tr(
            '主机密钥已变化，连接被拒绝。请核对服务器身份并检查 known_hosts。当前指纹：{fingerprint}',
            { fingerprint: info.fingerprint },
          ),
        )
      if (info.status === 'unknown') await trust.request(snapshot, info)
      if (attempts.get(id) !== attempt) return
      await desktop.TestConnection(id)
      if (attempts.get(id) !== attempt) return
      server.status = ServerStatus.ServerStatusConnected
      server.lastConnected = new Date().toISOString()
      if (announce)
        toast.add({ color: 'success', title: tr('服务器 {name} 连接成功', { name: server.name }) })
    } catch (error) {
      if (attempts.get(id) !== attempt) return
      server.status = ServerStatus.ServerStatusDisconnected
      toast.add({ color: 'error', title: tr('连接失败'), description: failureText(error) })
      throw error
    }
  }

  // 断开服务器
  const disconnectServer = (id: string) => {
    attempts.set(id, (attempts.get(id) ?? 0) + 1)
    const server = servers.value.find((s) => s.id === id)
    if (server) {
      server.status = ServerStatus.ServerStatusDisconnected
      if (currentServerId.value === id) {
        currentServerId.value = ''
      }
      toast.add({ color: 'info', title: String(tr('服务器 {name} 已断开', { name: server.name })) })
    }
  }

  const forgetServer = (id: string) => {
    attempts.set(id, (attempts.get(id) ?? 0) + 1)
    trust.cancelServer(id)
    servers.value = servers.value.filter((server) => server.id !== id)
    if (currentServerId.value === id) currentServerId.value = servers.value[0]?.id ?? ''
  }

  // 获取服务器
  const getServerById = (id: string) => {
    return servers.value.find((s) => s.id === id)
  }

  return {
    // 状态
    servers,
    currentServerId,

    // 计算属性
    currentServer,
    connectedServers,

    // 方法
    init,
    setCurrentServer,
    updateServer,
    connectServer,
    disconnectServer,
    forgetServer,
    getServerById,
  }
})
