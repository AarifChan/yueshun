<script lang="ts" setup>
import type { IMallStatement } from '@/api/types/mall-me'
import { onShow } from '@dcloudio/uni-app'
import { formatMoney, getMallStatement } from '@/api/mall-me'

definePage({
  style: { navigationBarTitleText: '往来对账' },
})

const data = ref<IMallStatement>({
  customerId: 0,
  accountName: '',
  payable: 0,
  prepaid: 0,
  creditLimit: 0,
  items: [],
})
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    data.value = await getMallStatement()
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
    <view class="bg-white px-16px py-16px">
      <view class="text-13px text-#6B7280">
        {{ data.accountName || '未绑定客户' }}
      </view>
      <view class="mt-16px flex">
        <view class="flex-1 text-center">
          <view class="text-18px font-semibold">
            {{ formatMoney(data.payable) }}
          </view>
          <view class="mt-4px text-12px text-#6B7280">
            应付款(元)
          </view>
        </view>
        <view class="flex-1 text-center">
          <view class="text-18px font-semibold">
            {{ formatMoney(data.prepaid) }}
          </view>
          <view class="mt-4px text-12px text-#6B7280">
            预付款(元)
          </view>
        </view>
        <view class="flex-1 text-center">
          <view class="text-18px font-semibold">
            {{ formatMoney(data.creditLimit) }}
          </view>
          <view class="mt-4px text-12px text-#6B7280">
            信用额度(元)
          </view>
        </view>
      </view>
    </view>
    <view v-if="!data.items?.length && !loading" class="py-80px text-center text-13px text-#9CA3AF">
      暂无对账单据
    </view>
    <view v-for="item in data.items" :key="`${item.source}-${item.id}`" class="mx-12px mt-12px rounded-10px bg-white px-14px py-14px">
      <view class="flex items-center justify-between">
        <view class="text-14px text-#111827">
          {{ item.type }} {{ item.billNo }}
        </view>
        <view class="text-14px font-semibold">
          ¥{{ formatMoney(item.amount) }}
        </view>
      </view>
      <view class="mt-6px text-12px text-#9CA3AF">
        {{ String(item.billDate || '').slice(0, 10) }}
      </view>
    </view>
  </view>
</template>
