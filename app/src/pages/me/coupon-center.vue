<script lang="ts" setup>
import type { IMallCoupon } from '@/api/types/mall-me'
import { onShow } from '@dcloudio/uni-app'
import { claimMallCoupon, formatMoney, getMallCoupons } from '@/api/mall-me'

definePage({
  style: { navigationBarTitleText: '领券中心' },
})

const scope = ref<'available' | 'mine'>('available')
const list = ref<IMallCoupon[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    list.value = (await getMallCoupons(scope.value)) || []
  }
  finally {
    loading.value = false
  }
}

function switchScope(next: 'available' | 'mine') {
  scope.value = next
  void load()
}

async function claim(item: IMallCoupon) {
  if (item.claimed) {
    return
  }
  try {
    await claimMallCoupon(item.id)
    uni.showToast({ title: '领取成功', icon: 'success' })
    await load()
  }
  catch (err) {
    console.error(err)
  }
}

onShow(() => {
  void load()
})
</script>

<template>
  <view class="min-h-screen bg-#F5F6F8">
    <view class="flex bg-white text-14px">
      <view class="flex-1 py-12px text-center" :class="scope === 'available' ? 'text-#2F6BFF font-semibold' : 'text-#6B7280'" @click="switchScope('available')">
        可领取
      </view>
      <view class="flex-1 py-12px text-center" :class="scope === 'mine' ? 'text-#2F6BFF font-semibold' : 'text-#6B7280'" @click="switchScope('mine')">
        我的优惠券
      </view>
    </view>
    <view v-if="!list.length && !loading" class="py-80px text-center text-13px text-#9CA3AF">
      {{ scope === 'mine' ? '暂无优惠券' : '暂无可领取的优惠券' }}
    </view>
    <view v-for="item in list" :key="item.id" class="mx-12px mt-12px flex overflow-hidden rounded-10px bg-white">
      <view class="w-100px flex flex-col items-center justify-center bg-#FFF1F2 py-16px text-#EF4444">
        <view class="text-20px font-semibold">
          ¥{{ formatMoney(item.faceValue) }}
        </view>
        <view class="mt-4px text-11px">
          满{{ formatMoney(item.minAmount) }}可用
        </view>
      </view>
      <view class="flex flex-1 items-center justify-between px-12px py-16px">
        <view class="min-w-0 pr-8px">
          <view class="truncate text-14px text-#111827 font-medium">
            {{ item.name }}
          </view>
          <view class="mt-6px text-11px text-#9CA3AF">
            {{ item.status === 'used' ? '已使用' : (item.validEnd ? `有效期至 ${String(item.validEnd).slice(0, 10)}` : '长期有效') }}
          </view>
        </view>
        <view
          v-if="scope === 'available'"
          class="shrink-0 rounded-full px-12px py-4px text-12px"
          :class="item.claimed ? 'bg-#E5E7EB text-#9CA3AF' : 'bg-#2F6BFF text-white'"
          @click="claim(item)"
        >
          {{ item.claimed ? '已领取' : '立即领取' }}
        </view>
      </view>
    </view>
  </view>
</template>
