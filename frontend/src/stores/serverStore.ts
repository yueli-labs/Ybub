import type { ServerFormData } from '@/types/server'
import { ServerStatus, type Server } from '@models'
import { ConfigManager } from '@services/conf'
import { SSHService } from '@services/server'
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
    servers.value = (await ConfigManager.ListServers()) ?? []
    // 默认选中第一个服务器
    if (servers.value.length > 0 && !currentServerId.value) {
      currentServerId.value = servers.value[0].id
    }

    // Load the interface immediately; connections proceed independently.
    for (const server of servers.value) {
      void connectServer(server.id).catch(() => {
        /* Connection errors have a toast. */
      })
    }
  }

  // 设置当前服务器
  const setCurrentServer = (serverId: string) => {
    currentServerId.value = serverId
  }

  const updateServer = async (id: string, server: ServerFormData) => {
    try {
      await ConfigManager.UpdateServer(id, server as Server)
      const existing = servers.value.find((item) => item.id === id)
      if (existing) Object.assign(existing, server)
      currentServerId.value = id
      void connectServer(id).catch(() => {
        /* Saved config remains editable when offline. */
      })
      return server
    } catch (error: any) {
      toast.add({ color: 'error', title: String('更新服务器失败: ' + error.message) })
      throw error
    }
  }

  // 连接服务器
  const connectServer = async (id: string) => {
    const server = servers.value.find((s) => s.id === id)
    if (!server) return

    const attempt = (attempts.get(id) ?? 0) + 1
    attempts.set(id, attempt)
    const snapshot = { ...server }
    server.status = ServerStatus.ServerStatusConnecting
    try {
      const info = await SSHService.InspectHostKey(snapshot)
      if (attempts.get(id) !== attempt) return
      if (info.status === 'changed')
        throw new Error(
          `主机密钥已变化，连接被拒绝。请核对服务器身份并检查 known_hosts。当前指纹：${info.fingerprint}`,
        )
      if (info.status === 'unknown') await trust.request(snapshot, info)
      if (attempts.get(id) !== attempt) return
      await SSHService.TestConnection(snapshot)
      if (attempts.get(id) !== attempt) return
      server.status = ServerStatus.ServerStatusConnected
      server.lastConnected = new Date()
      toast.add({ color: 'success', title: String(`服务器 ${server.name} 连接成功`) })
    } catch (error: any) {
      if (attempts.get(id) !== attempt) return
      server.status = ServerStatus.ServerStatusDisconnected
      toast.add({ color: 'error', title: String(`连接失败: ${error.message}`) })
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
      toast.add({ color: 'info', title: String(`服务器 ${server.name} 已断开`) })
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
