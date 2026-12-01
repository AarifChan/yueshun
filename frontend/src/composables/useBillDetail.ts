import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import api from '@/api/client'
import { ElMessage } from 'element-plus'
import { useSettingsStore } from '@/stores/settings'

export interface BillDetailOptions {
  baseUrl: string
  defaultForm: () => Record<string, any>
  defaultItem: () => Record<string, any>
  statusActions?: Record<string, { label: string; api: string; method?: string }[]>
}

export function useBillDetail(options: BillDetailOptions) {
  const { baseUrl, defaultForm, defaultItem } = options
  const router = useRouter()
  const route = useRoute()
  const settingsStore = useSettingsStore()

  const form = ref<Record<string, any>>(defaultForm())
  const items = ref<Record<string, any>[]>([])
  const loading = ref(false)
  const saving = ref(false)
  const mode = ref<'create' | 'edit' | 'view'>('view')
  const isEditable = computed(() => mode.value === 'create' || mode.value === 'edit')

  function initCreate() {
    mode.value = 'create'
    form.value = defaultForm()
    items.value = []
  }

  async function loadDetail(id: string | number) {
    loading.value = true
    try {
      const res = await api.get(`${baseUrl}/${id}`)
      if (res.data.code === 0 || res.data.code === 200) {
        const data = res.data.data
        form.value = { ...data }
        items.value = data.items || data.details || []
      }
    } catch (error: any) {
      ElMessage.error(error.message || '加载失败')
    } finally {
      loading.value = false
    }
  }

  function setMode(m: 'create' | 'edit' | 'view') {
    mode.value = m
  }

  function addItem() {
    items.value.push(defaultItem())
  }

  function removeItem(index: number) {
    items.value.splice(index, 1)
  }

  async function save() {
    saving.value = true
    try {
      const raw = { ...form.value, items: items.value } as Record<string, any>
      const { id: _id, createdAt: _c, updatedAt: _u, ...payload } = raw
      const res = mode.value === 'create'
        ? await api.post(baseUrl, payload)
        : await api.put(`${baseUrl}/${form.value.id}`, payload)
      if (res.data.code === 0 || res.data.code === 200) {
        ElMessage.success('保存成功')
        const wasCreate = mode.value === 'create'
        const savedId = res.data.data?.id ?? res.data.data
        if (wasCreate && settingsStore.get('bill.continuousCreate', '1') === '1') {
          // 连续新增：保存后跳转至空白新增页
          initCreate()
          if (route.params.id) {
            router.replace({ name: String(route.name), params: { ...route.params, id: 'new' }, query: {} })
          }
        } else if (wasCreate && savedId) {
          // 停留：切换到已保存单据的详情页
          mode.value = 'view'
          router.replace({ name: String(route.name), params: { ...route.params, id: String(savedId) }, query: {} })
        } else {
          // 编辑保存后停留在当前详情页
          if (form.value.id) await loadDetail(form.value.id)
          mode.value = 'view'
        }
      } else {
        ElMessage.error(res.data.message || '保存失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '保存失败')
    } finally {
      saving.value = false
    }
  }

  async function doStatusAction(action: { api: string; method?: string }) {
    try {
      const method = (action.method || 'put').toLowerCase()
      const url = action.api.replace(':id', String(form.value.id))
      let res
      if (method === 'post') {
        res = await api.post(url)
      } else if (method === 'delete') {
        res = await api.delete(url)
      } else {
        res = await api.put(url)
      }
      if (res.data.code === 0 || res.data.code === 200) {
        ElMessage.success('操作成功')
        await loadDetail(form.value.id)
      } else {
        ElMessage.error(res.data.message || '操作失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '操作失败')
    }
  }

  function goBack() {
    router.back()
  }

  const totalAmount = computed(() => {
    return items.value.reduce((sum, item) => sum + (item.totalAmount || item.amount || 0), 0)
  })

  const totalQuantity = computed(() => {
    return items.value.reduce((sum, item) => sum + (item.quantity || 0), 0)
  })

  return {
    form, items, loading, saving, mode, isEditable,
    initCreate, loadDetail, addItem, removeItem, save,
    doStatusAction, goBack, totalAmount, totalQuantity, setMode,
  }
}
