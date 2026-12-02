<script lang="ts" setup>
import { onShow } from '@dcloudio/uni-app'
import { getMallDownloads } from '@/api/mall-me'

definePage({
  style: { navigationBarTitleText: '下载中心' },
})

const total = ref(0)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await getMallDownloads()
    total.value = res.total || 0
  }
  finally {
    loading.value = false
  }
}

onShow(() => {
  void load()
})
</script>

<template>
  <view class="min-h-screen bg-#F5F6F8">
    <view class="py-80px text-center text-13px text-#9CA3AF">
      {{ loading ? '加载中...' : (total ? `共 ${total} 个文件` : '暂无可下载文件') }}
    </view>
  </view>
</template>
