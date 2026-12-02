<script lang="ts" setup>
import type { IMallMeOrder, MallOrderTab } from '@/api/types/mall-me'
import { onLoad, onPullDownRefresh, onReachBottom } from '@dcloudio/uni-app'
import { formatMoney, getMallMeOrders } from '@/api/mall-me'

const tabs: { key: MallOrderTab, label: string }[] = [
  { key: 'all', label: '全部' },
  { key: 'pendingPay', label: '待付款' },
  { key: 'pendingAudit', label: '待审核' },
  { key: 'pendingShip', label: '待发货' },
  { key: 'pendingReceive', label: '待收货' },
  { key: 'returns', label: '退货单' },
]

const activeTab = ref<MallOrderTab>('all')
const list = ref<IMallMeOrder[]>([])
const page = ref(1)
const total = ref(0)
const loading = ref(false)
const finished = computed(() => list.value.length >= total.value)

definePage({
  style: {
    navigationBarTitleText: '我的订单',
    enablePullDownRefresh: true,
  },
})

async function load(reset = false) {
  if (loading.value) {
    return
  }
  if (reset) {
    page.value = 1
    list.value = []
    total.value = 0
  }
  loading.value = true
  try {
    const res = await getMallMeOrders({ tab: activeTab.value, page: page.value, pageSize: 20 })
    total.value = res.total || 0
    list.value = reset ? (res.list || []) : [...list.value, ...(res.list || [])]
    page.value += 1
  }
  finally {
    loading.value = false
  }
}

function changeTab(tab: MallOrderTab) {
  if (activeTab.value === tab) {
    return
  }
  activeTab.value = tab
  void load(true)
}

function formatDate(value?: string) {
  if (!value) {
    return ''
  }
  return String(value).slice(0, 10)
}

onLoad((query) => {
  const tab = (query?.tab || 'all') as MallOrderTab
  if (tabs.some(item => item.key === tab)) {
    activeTab.value = tab
  }
  void load(true)
})

onPullDownRefresh(async () => {
  await load(true)
  uni.stopPullDownRefresh()
})

onReachBottom(() => {
  if (!finished.value) {
    void load()
  }
})
</script>

<template>
  <view class="min-h-screen bg-#F5F6F8">
    <view class="sticky top-0 z-10 flex bg-white text-13px">
      <view
        v-for="item in tabs"
        :key="item.key"
        class="flex-1 py-12px text-center"
        :class="activeTab === item.key ? 'text-#2F6BFF font-semibold border-b-2 border-#2F6BFF' : 'text-#6B7280'"
        @click="changeTab(item.key)"
      >
        {{ item.label }}
      </view>
    </view>

    <view v-if="!list.length && !loading" class="py-80px text-center text-13px text-#9CA3AF">
      暂无订单
    </view>

    <view
      v-for="item in list"
      :key="`${item.source}-${item.id}`"
      class="mx-12px mt-12px rounded-10px bg-white px-14px py-14px"
    >
      <view class="flex items-center justify-between">
        <view class="text-14px text-#111827 font-medium">
          {{ item.billNo }}
        </view>
        <view class="text-12px text-#2F6BFF">
          {{ item.statusText }}
        </view>
      </view>
      <view class="mt-8px flex items-center justify-between text-12px text-#6B7280">
        <text>{{ formatDate(item.billDate) }}</text>
        <text class="text-15px text-#111827 font-semibold">
          ¥{{ formatMoney(item.amount) }}
        </text>
      </view>
    </view>

    <view v-if="loading" class="py-16px text-center text-12px text-#9CA3AF">
      加载中...
    </view>
    <view v-else-if="list.length && finished" class="py-16px text-center text-12px text-#9CA3AF">
      没有更多了
    </view>
  </view>
</template>
