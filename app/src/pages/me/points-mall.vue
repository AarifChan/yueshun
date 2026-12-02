<script lang="ts" setup>
import type { IMallPointExchange } from '@/api/types/mall-me'
import { onShow } from '@dcloudio/uni-app'
import { getMallPointExchanges } from '@/api/mall-me'
import { resolveFileUrl } from '@/utils'

definePage({
  style: { navigationBarTitleText: '积分商城' },
})

const points = ref(0)
const list = ref<IMallPointExchange[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    const res = await getMallPointExchanges()
    points.value = res.points || 0
    list.value = res.list || []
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
    <view class="bg-#2F6BFF px-16px py-20px text-white">
      <view class="text-12px text-white/80">
        当前积分
      </view>
      <view class="mt-6px text-28px font-semibold">
        {{ points }}
      </view>
    </view>
    <view v-if="!list.length && !loading" class="py-80px text-center text-13px text-#9CA3AF">
      暂无可兑换商品
    </view>
    <view
      v-for="item in list"
      :key="item.id"
      class="mx-12px mt-12px flex items-center rounded-10px bg-white p-12px"
    >
      <image class="h-64px w-64px shrink-0 rounded-8px bg-#F3F4F6" :src="resolveFileUrl(item.image) || '/static/images/default-avatar.png'" mode="aspectFill" />
      <view class="ml-12px min-w-0 flex-1">
        <view class="truncate text-14px text-#111827">
          {{ item.product || item.code }}
        </view>
        <view class="mt-8px text-14px text-#F59E0B font-semibold">
          {{ item.points }} 积分
        </view>
      </view>
    </view>
  </view>
</template>
