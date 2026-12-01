import { defineStore } from 'pinia'
import api from '@/api/client'

/** 公司级键值设置（对应后端 /api/v1/settings，company_settings 表） */
export const useSettingsStore = defineStore('settings', {
  state: () => ({
    values: {} as Record<string, string>,
    loaded: false,
  }),
  actions: {
    async load(force = false) {
      if (this.loaded && !force) return
      try {
        const res = await api.get('/api/v1/settings')
        if (res.data.code === 0 || res.data.code === 200) {
          this.values = res.data.data || {}
          this.loaded = true
        }
      } catch {
        // 设置加载失败不阻塞业务
      }
    },
  },
  getters: {
    get: (s) => (key: string, def = '') => s.values[key] ?? def,
  },
})
