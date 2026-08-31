export function useDialog<T extends object>() {
  const state = reactive({ open: false, mode: 'create' as 'create' | 'update' })
  const editingData = shallowRef<T | null>(null)
  const initialData = computed(() => editingData.value)
  function openCreate() {
    state.mode = 'create'
    editingData.value = null
    state.open = true
  }
  function openUpdate(data: T) {
    state.mode = 'update'
    editingData.value = data
    state.open = true
  }
  function close() {
    state.open = false
  }
  return { state, initialData, openCreate, openUpdate, close }
}
