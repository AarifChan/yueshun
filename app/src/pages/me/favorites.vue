<script lang="ts" setup>
import type { IMallFavorite } from '@/api/types/mall-me'
import { onShow } from '@dcloudio/uni-app'
import { deleteMallFavorite, formatMoney, getMallFavorites } from '@/api/mall-me'
import { resolveFileUrl } from '@/utils'

definePage({
  style: { navigationBarTitleText: '收藏商品' },
})

const list = ref<IMallFavorite[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    list.value = (await getMallFavorites()) || []
  }
  finally {
    loading.value = false
  }
}

async function remove(item: IMallFavorite) {
  const confirm = await uni.showModal({ title: '提示', content: '取消收藏该商品？' })
  if (!confirm.confirm) {
    return
  }
  await deleteMallFavorite(item.id)
  await load()
}

onShow(() => {
  void load()
})
</script>

<template>
  <view class="min-h-screen bg-#F5F6F8">
    <view v-if="!list.length && !loading" class="py-80px text-center text-13px text-#9CA3AF">
      暂无收藏商品
    </view>
    <view v-for="item in list" :key="item.id" class="mx-12px mt-12px flex items-center rounded-10px bg-white p-12px">
      <image class="h-64px w-64px shrink-0 rounded-8px bg-#F3F4F6" :src="resolveFileUrl(item.image) || '/static/images/default-avatar.png'" mode="aspectFill" />
      <view class="ml-12px min-w-0 flex-1">
        <view class="truncate text-14px text-#111827">
          {{ item.name }}
        </view>
        <view class="mt-4px text-12px text-#9CA3AF">
          {{ item.specification || item.code }}
        </view>
        <view class="mt-6px text-14px text-#EF4444 font-semibold">
          ¥{{ formatMoney(item.purchasePrice || item.retailPrice) }}
        </view>
      </view>
      <view class="ml-8px shrink-0 text-12px text-#9CA3AF" @click="remove(item)">
        取消收藏
      </view>
    </view>
  </view>
</template>
