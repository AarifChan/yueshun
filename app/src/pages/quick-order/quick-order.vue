<script lang="ts" setup>
import type { ICategoryTreeNode, IMallProduct } from '@/api/types/mall'
import type { IMallFavorite } from '@/api/types/mall-me'
import { getCategoryTree, getMallOrder, getMallProductDetail, getMallProductPage } from '@/api/mall'
import { deleteMallFavorite, getMallFavorites, getMallMeOrders } from '@/api/mall-me'
import MallEmptyState from '@/components/mall/MallEmptyState.vue'
import MallSpecSheet from '@/components/mall/MallSpecSheet.vue'
import { useTokenStore } from '@/store/token'
import { resolveFileUrl } from '@/utils'
import { mapProductDetail } from '@/utils/mallCart'

defineOptions({
  name: 'QuickOrderPage',
})
definePage({
  style: {
    navigationBarTitleText: '快速下单',
  },
})

type QuickTab = 'bought' | 'favorite' | 'scan'
type ScanMode = 'camera' | 'manual'

const tokenStore = useTokenStore()
const tab = ref<QuickTab>('bought')
const managing = ref(false)
const showBoughtSearch = ref(false)
const boughtKeyword = ref('')
const favoriteKeyword = ref('')
const boughtSort = ref<'orderTime'>('orderTime')
const boughtCategoryId = ref(0)
const favoriteCategoryId = ref(0)
const categories = ref<ICategoryTreeNode[]>([])
const scanMode = ref<ScanMode>('camera')
const manualCode = ref('')
const scanning = ref(false)

const boughtLoading = ref(false)
const favoriteLoading = ref(false)
const boughtList = ref<Array<{ product: IMallProduct, lastOrderAt: string }>>([])
const favoriteList = ref<IMallFavorite[]>([])

const sheetVisible = ref(false)
const sheetProductId = ref(0)

const boughtVisible = computed(() => {
  let list = boughtList.value
  if (boughtCategoryId.value) {
    list = list.filter(item => item.product.categoryId === boughtCategoryId.value)
  }
  const kw = boughtKeyword.value.trim()
  if (kw) {
    list = list.filter((item) => {
      const p = item.product
      return [p.name, p.mallName, p.code, p.barcode].some(field => (field || '').includes(kw))
    })
  }
  return list
})

const favoriteVisible = computed(() => {
  let list = favoriteList.value
  const kw = favoriteKeyword.value.trim()
  if (kw) {
    list = list.filter(item => [item.name, item.code, item.specification].some(field => (field || '').includes(kw)))
  }
  return list
})

const categoryLabel = computed(() => {
  const id = tab.value === 'favorite' ? favoriteCategoryId.value : boughtCategoryId.value
  if (!id) {
    return '全部分类'
  }
  return categories.value.find(item => item.id === id)?.name || '全部分类'
})

function goShop() {
  uni.switchTab({ url: '/pages/index/index' })
}

function openSheet(productId: number) {
  if (!productId) {
    return
  }
  sheetProductId.value = productId
  sheetVisible.value = true
}

function switchTab(next: QuickTab) {
  tab.value = next
  managing.value = false
  if (next === 'bought') {
    loadBought()
  }
  if (next === 'favorite') {
    loadFavorites()
  }
}

async function loadCategories() {
  try {
    categories.value = await getCategoryTree()
  }
  catch {
    categories.value = []
  }
}

async function loadBought() {
  if (!tokenStore.updateNowTime().hasLogin) {
    boughtList.value = []
    return
  }
  boughtLoading.value = true
  try {
    const res = await getMallMeOrders({ tab: 'all', page: 1, pageSize: 50 })
    const orders = (res.list || []).filter(item => item.source === 'mall_order')
    const map = new Map<number, { product: IMallProduct, lastOrderAt: string }>()
    for (const order of orders) {
      try {
        const detail = await getMallOrder(order.id)
        for (const item of detail.items || []) {
          const productId = item.product?.id || item.productId
          if (!productId) {
            continue
          }
          let product = item.product && item.product.id ? item.product : map.get(productId)?.product
          if (!product || !product.name) {
            try {
              product = mapProductDetail(await getMallProductDetail(productId)) || product
            }
            catch {
              product = product || { id: productId } as IMallProduct
            }
          }
          if (!product?.id) {
            continue
          }
          const prev = map.get(product.id)
          if (!prev || String(order.billDate) > String(prev.lastOrderAt)) {
            map.set(product.id, { product, lastOrderAt: String(order.billDate || '') })
          }
        }
      }
      catch {
        // 订单详情拉不到时跳过该单，不编造买过商品
      }
    }
    const list = Array.from(map.values())
    list.sort((a, b) => String(b.lastOrderAt).localeCompare(String(a.lastOrderAt)))
    boughtList.value = list
  }
  catch {
    boughtList.value = []
  }
  finally {
    boughtLoading.value = false
  }
}

async function loadFavorites() {
  if (!tokenStore.updateNowTime().hasLogin) {
    favoriteList.value = []
    return
  }
  favoriteLoading.value = true
  try {
    favoriteList.value = (await getMallFavorites()) || []
  }
  catch {
    favoriteList.value = []
  }
  finally {
    favoriteLoading.value = false
  }
}

function pickCategory() {
  const options = [{ id: 0, name: '全部分类' }, ...categories.value.map(item => ({ id: item.id, name: item.name }))]
  uni.showActionSheet({
    itemList: options.map(item => item.name),
    success: (res) => {
      const picked = options[res.tapIndex]
      if (!picked) {
        return
      }
      if (tab.value === 'favorite') {
        favoriteCategoryId.value = picked.id
      }
      else {
        boughtCategoryId.value = picked.id
      }
    },
  })
}

function pickBoughtSort() {
  uni.showActionSheet({
    itemList: ['按下单时间'],
    success: () => {
      boughtSort.value = 'orderTime'
    },
  })
}

async function removeFavorite(item: IMallFavorite) {
  try {
    await deleteMallFavorite(item.id)
    favoriteList.value = favoriteList.value.filter(row => row.id !== item.id)
  }
  catch {
    uni.showToast({ title: '删除失败', icon: 'none' })
  }
}

function handleScanResult(code: string) {
  const value = (code || '').trim()
  if (!value) {
    return
  }
  searchByCode(value)
}

async function searchByCode(code: string) {
  try {
    const res = await getMallProductPage({ page: 1, pageSize: 5, keyword: code, orderBy: 'mallSortWeight', order: 'desc' })
    const list = res.list || []
    const exact = list.find(item => item.barcode === code || item.code === code) || (list.length === 1 ? list[0] : undefined)
    if (exact?.id) {
      openSheet(exact.id)
      return
    }
    if (list.length > 1) {
      uni.showToast({ title: '找到多个商品，请输入更准确的条码', icon: 'none' })
      return
    }
    uni.showToast({ title: '未找到对应商品', icon: 'none' })
  }
  catch {
    uni.showToast({ title: '查找商品失败', icon: 'none' })
  }
}

function startScan() {
  if (scanning.value) {
    return
  }
  // #ifdef H5
  if (scanMode.value === 'camera') {
    uni.showToast({ title: 'H5 请切换为输入条码', icon: 'none' })
    scanMode.value = 'manual'
    return
  }
  // #endif
  if (scanMode.value === 'manual') {
    if (!manualCode.value.trim()) {
      uni.showToast({ title: '请输入条码', icon: 'none' })
      return
    }
    searchByCode(manualCode.value.trim())
    return
  }
  scanning.value = true
  uni.scanCode({
    scanType: ['barCode', 'qrCode'],
    success: (res) => {
      if (res.result) {
        handleScanResult(res.result)
      }
    },
    fail: () => {
      uni.showToast({ title: '扫码已取消', icon: 'none' })
    },
    complete: () => {
      scanning.value = false
    },
  })
}

function toggleScanMode() {
  scanMode.value = scanMode.value === 'camera' ? 'manual' : 'camera'
  if (scanMode.value === 'manual') {
    // #ifdef MP-WEIXIN
    uni.showToast({ title: '已切换为输入条码', icon: 'none' })
    // #endif
  }
}

onShow(() => {
  if (tab.value === 'bought') {
    loadBought()
  }
  if (tab.value === 'favorite') {
    loadFavorites()
  }
})

onLoad(() => {
  loadCategories()
  loadBought()
})
</script>

<template>
  <view class="box-border h-screen flex flex-col bg-white pb-50px">
    <view class="flex items-end px-8px">
      <view
        v-for="item in [
          { key: 'bought', label: '买过' },
          { key: 'favorite', label: '收藏' },
          { key: 'scan', label: '扫码' },
        ]"
        :key="item.key"
        class="h-44px flex flex-1 flex-col items-center justify-end"
        @click="switchTab(item.key as QuickTab)"
      >
        <text class="pb-8px text-15px" :class="tab === item.key ? 'text-primary font-medium' : 'text-#303133'">
          {{ item.label }}
        </text>
        <view class="h-3px w-28px rounded-full" :class="tab === item.key ? 'bg-primary' : 'bg-transparent'" />
      </view>
    </view>

    <view v-if="tab === 'bought'" class="flex items-center border-#f0f0f0 border-b border-solid px-12px py-10px">
      <view class="flex flex-1 items-center text-13px text-primary" @click="pickBoughtSort">
        <text>按下单时间</text>
        <view class="i-carbon-chevron-down ml-2px text-12px" />
      </view>
      <view class="flex flex-1 items-center justify-center text-13px text-#303133" @click="pickCategory">
        <text>{{ categoryLabel }}</text>
        <view class="i-carbon-chevron-down ml-2px text-12px text-#c0c4cc" />
      </view>
      <view class="flex flex-1 items-center justify-end text-13px text-#303133">
        <view class="i-carbon-search mr-12px text-18px" @click="showBoughtSearch = !showBoughtSearch" />
        <text @click="managing = !managing">
          管理
        </text>
      </view>
    </view>

    <view v-if="tab === 'bought' && showBoughtSearch" class="px-12px py-8px">
      <view class="h-32px flex items-center rounded-full bg-#f2f3f5 px-12px">
        <view class="i-carbon-search mr-6px text-14px text-#909399" />
        <input
          v-model="boughtKeyword"
          class="flex-1 text-13px"
          placeholder="请输入商品名称/编号/条码"
          confirm-type="search"
        >
      </view>
    </view>

    <view v-if="tab === 'favorite'" class="flex items-center px-12px py-8px">
      <view class="mr-8px h-32px w-32px flex items-center justify-center" @click="pickCategory">
        <view class="i-carbon-list text-20px text-#606266" />
      </view>
      <view class="h-32px flex flex-1 items-center rounded-full bg-#f2f3f5 px-12px">
        <view class="i-carbon-search mr-6px text-14px text-#909399" />
        <input
          v-model="favoriteKeyword"
          class="flex-1 text-13px"
          placeholder="请输入商品名称/编号/条码"
          confirm-type="search"
        >
      </view>
      <text class="ml-10px text-13px text-#303133" @click="managing = !managing">
        管理
      </text>
    </view>

    <scroll-view v-if="tab === 'bought'" scroll-y class="min-h-0 flex-1">
      <view v-if="boughtLoading" class="py-20px text-center text-13px text-#909399">
        加载中...
      </view>
      <MallEmptyState v-else-if="!boughtVisible.length" text="暂无数据" @action="goShop" />
      <view
        v-for="item in boughtVisible"
        :key="item.product.id"
        class="flex items-center border-#f5f5f5 border-b border-solid px-12px py-12px"
        @click="openSheet(item.product.id)"
      >
        <image
          v-if="resolveFileUrl(item.product.image)"
          :src="resolveFileUrl(item.product.image)"
          class="h-64px w-64px shrink-0 rounded-6px bg-#f7f8fa"
          mode="aspectFill"
        />
        <view v-else class="h-64px w-64px flex shrink-0 items-center justify-center rounded-6px bg-#f7f8fa">
          <view class="i-carbon-image text-22px text-#dcdfe6" />
        </view>
        <view class="ml-10px min-w-0 flex-1">
          <view class="line-clamp-2 text-14px text-#303133">
            {{ item.product.mallName || item.product.name }}
          </view>
          <view class="mt-4px text-12px text-#909399">
            编号：{{ item.product.code }}
          </view>
        </view>
      </view>
    </scroll-view>

    <scroll-view v-if="tab === 'favorite'" scroll-y class="min-h-0 flex-1">
      <view v-if="favoriteLoading" class="py-20px text-center text-13px text-#909399">
        加载中...
      </view>
      <MallEmptyState v-else-if="!favoriteVisible.length" text="暂无数据" @action="goShop" />
      <view
        v-for="item in favoriteVisible"
        :key="item.id"
        class="flex items-center border-#f5f5f5 border-b border-solid px-12px py-12px"
        @click="openSheet(item.productId)"
      >
        <image
          v-if="resolveFileUrl(item.image)"
          :src="resolveFileUrl(item.image)"
          class="h-64px w-64px shrink-0 rounded-6px bg-#f7f8fa"
          mode="aspectFill"
        />
        <view v-else class="h-64px w-64px flex shrink-0 items-center justify-center rounded-6px bg-#f7f8fa">
          <view class="i-carbon-image text-22px text-#dcdfe6" />
        </view>
        <view class="ml-10px min-w-0 flex-1">
          <view class="line-clamp-2 text-14px text-#303133">
            {{ item.name }}
          </view>
          <view class="mt-4px text-12px text-#909399">
            编号：{{ item.code }}
          </view>
        </view>
        <view v-if="managing" class="ml-8px text-13px text-#f56c6c" @click.stop="removeFavorite(item)">
          删除
        </view>
      </view>
    </scroll-view>

    <view v-if="tab === 'scan'" class="flex-1 px-16px pt-16px">
      <view
        class="h-220px flex items-center justify-center border-2 border-primary border-solid rounded-12px"
        @click="startScan"
      >
        <text class="text-16px text-primary">
          立即扫描商品条形码
        </text>
      </view>
      <view v-if="scanMode === 'manual'" class="mt-12px h-40px flex items-center rounded-8px bg-#f5f6f8 px-12px">
        <input
          v-model="manualCode"
          class="flex-1 text-14px"
          placeholder="请输入商品条码"
          confirm-type="search"
          @confirm="startScan"
        >
        <text class="ml-8px text-13px text-primary" @click="startScan">
          查找
        </text>
      </view>
      <view class="mt-12px h-40px flex items-center justify-between rounded-8px bg-#f5f6f8 px-12px">
        <text class="text-13px text-#909399">
          无法识别条码？切换扫码模式试试
        </text>
        <view class="flex items-center text-13px text-primary" @click="toggleScanMode">
          <view class="i-carbon-renew mr-2px text-14px" />
          <text>切换</text>
        </view>
      </view>
    </view>

    <MallSpecSheet v-model:visible="sheetVisible" :product-id="sheetProductId" />
  </view>
</template>
