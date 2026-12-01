import type { Ref } from 'vue'
export function useProjectGroups(search: Ref<string>, backupsOnly = false) {
  const servers = useServerStore()
  const projects = useProjectStore()
  const available = computed(() =>
    projects.projects.filter((p) => !backupsOnly || p.enableBackup || p.databaseBackup),
  )
  const groups = computed(() => {
    const query = search.value.trim().toLowerCase()
    return servers.servers
      .map((server) => ({
        server,
        projects: available.value.filter(
          (p) =>
            p.serverId === server.id &&
            [
              p.name,
              p.path,
              p.dataPath ?? '',
              p.schedule,
              server.name,
              ...(p.databaseBackup?.databases ?? []),
            ].some((v) => v.toLowerCase().includes(query)),
        ),
      }))
      .filter((g) => g.projects.length)
  })
  return { available, groups }
}
