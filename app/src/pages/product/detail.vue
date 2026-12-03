<script lang="ts" setup>
import type { IMallFavorite } from '@/api/types/mall-me'
import type { IMallProduct, IMallProductSpec, IMallProductUnit } from '@/api/types/mall'
import { onLoad, onShareAppMessage, onShow, onUnload } from '@dcloudio/uni-app'
import { addMallFavorite, deleteMallFavorite, getMallFavorites } from '@/api/mall-me'
import { getMallProductDetail } from '@/api/mall'
import MallQtyStepper from '@/components/mall/MallQtyStepper.vue'
import { useMallCart } from '@/hooks/useMallCart'
import { useTokenStore } from '@/store/token'
import { resolveFileUrl } from '@/utils'
import {
  detailDisplayPrice,
  formatDetailPrice,
  formatRemainStock,
  formatSeckillCountdown,
  formatSoldQty,
  isActiveSeckill,
  parseMallProductDetail,
  unitStock,
  visibleSpecs,
  defaultSaleUnit,
  type IParsedMallProductDetail,
} from '@/utils/mallProductDetail'

defineOptions({
  name: 'ProductDetailPage',
})
definePage({
  style: {
    navigationStyle: 'custom',
    navigationBarTitleText: '商品详情',
    backgroundColor: '#ffffff',
  },
})

const cart = useMallCart()
/** 购物车数量（useMallCart 返回的 count 是 ref，模板里需手动解包） */
const cartCount = computed(() => cart.count.value)
const tokenStore = useTokenStore()

const productId = ref(0)
const loading = ref(false)
const detail = ref<IParsedMallProductDetail | null>(null)
const keyword = ref('')
const statusBarHeight = ref(0)
/** 为微信右上角胶囊（更多 + 圆形按钮）留出空间，H5 无胶囊时保持小边距 */
const menuRight = ref(8)
const imageTab = ref<'main' | 'spec'>('main')
const imageIndex = ref(0)
const selectedUnitId = ref(0)
const selectedSpecId = ref(0)
const selectedWarehouseId = ref(0)
const inStockOnly = ref(false)
const qtyMap = ref<Record<number, number>>({})
const favorite = ref<IMallFavorite | null>(null)
const countdown = ref('')
let countdownTimer: ReturnType<typeof setInterval> | null = null

const product = computed(() => detail.value?.product || null)
const displayName = computed(() => product.value?.mallName || product.value?.name || '')
const selectedUnit = computed<IMallProductUnit | null>(() => {
  const units = unitOptions.value
  return units.find(item => item.id === selectedUnitId.value) || units[0] || null
})
const unitOptions = computed<IMallProductUnit[]>(() => {
  const units = detail.value?.units || []
  if (units.length) {
    return units
  }
  const name = product.value?.unit
  if (!name) {
    return []
  }
  return [{
    id: 0,
    productId: product.value?.id || 0,
    name,
    conversion: 1,
    isDefault: true,
    allowSale: 1,
    defaultSale: 1,
  }]
})
const currentStock = computed(() => {
  const warehouses = detail.value?.warehouses || []
  const current = warehouses.find(item => item.id === selectedWarehouseId.value)
  const base = current ? Number(current.stock) || 0 : Number(detail.value?.totalStock) || 0
  return unitStock(base, selectedUnit.value)
})
const displaySpecs = computed(() => {
  const specs = (detail.value?.specs || []).map(item => ({
    ...item,
    stock: currentStock.value,
    unit: selectedUnit.value?.name || item.unit || product.value?.unit || '',
    price: detailDisplayPrice(product.value, selectedUnit.value, item),
  }))
  return visibleSpecs(specs, inStockOnly.value)
})
const selectedSpec = computed(() => {
  return displaySpecs.value.find(item => item.id === selectedSpecId.value) || displaySpecs.value[0] || null
})
const displayPrice = computed(() => detailDisplayPrice(product.value, selectedUnit.value, selectedSpec.value))
const unitName = computed(() => selectedUnit.value?.name || product.value?.unit || '')
const selectedLabel = computed(() => selectedSpec.value?.specValue || product.value?.specification || '')
const warehouseLabel = computed(() => {
  const current = (detail.value?.warehouses || []).find(item => item.id === selectedWarehouseId.value)
  return current?.name || detail.value?.warehouseName || '主仓库'
})
const mainImages = computed(() => (detail.value?.mainImages || []).map(src => resolveFileUrl(src)).filter(Boolean))
const specImages = computed(() => (detail.value?.specImages || []).map(src => resolveFileUrl(src)).filter(Boolean))
const currentImages = computed(() => imageTab.value === 'spec' ? specImages.value : mainImages.value)
const currentImage = computed(() => currentImages.value[imageIndex.value] || currentImages.value[0] || '')
const thumbUrl = computed(() => mainImages.value[0] || resolveFileUrl(product.value?.image) || '')
const seckillOn = computed(() => isActiveSeckill(detail.value?.seckill || null))
const favorited = computed(() => !!favorite.value)
const salesText = computed(() => formatSoldQty(detail.value?.salesQty || 0))

watch(currentImages, (list) => {
  if (imageIndex.value >= list.length) {
    imageIndex.value = 0
  }
})

watch(displaySpecs, (list) => {
  if (list.length && !list.some(item => item.id === selectedSpecId.value)) {
    selectedSpecId.value = list[0].id
  }
})

function clearCountdown() {
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
  countdown.value = ''
}

function tickCountdown() {
  const seckill = detail.value?.seckill
  if (!isActiveSeckill(seckill || null)) {
    countdown.value = ''
    return
  }
  countdown.value = formatSeckillCountdown(seckill!.endAt)
}

function startCountdown() {
  clearCountdown()
  tickCountdown()
  if (!seckillOn.value) {
    return
  }
  countdownTimer = setInterval(tickCountdown, 1000)
}

function productForCart(): IMallProduct | null {
  if (!product.value) {
    return null
  }
  return {
    ...product.value,
    purchasePrice: displayPrice.value,
    defaultPrice: displayPrice.value,
    retailPrice: displayPrice.value,
  }
}

async function loadDetail() {
  if (!productId.value) {
    return
  }
  loading.value = true
  try {
    const data = await getMallProductDetail(productId.value)
    const parsed = parseMallProductDetail(data)
    detail.value = parsed
    if (!parsed) {
      uni.showToast({ title: '商品不存在', icon: 'none' })
      return
    }
    const unit = defaultSaleUnit(parsed.units, parsed.product.unit)
    selectedUnitId.value = unit?.id || 0
    selectedSpecId.value = parsed.specs[0]?.id || 0
    const designated = Number((data.product as { warehouseId?: number } | undefined)?.warehouseId) || 0
    const warehouses = parsed.warehouses || []
    selectedWarehouseId.value = (designated && warehouses.find(item => item.id === designated)?.id)
      || warehouses[0]?.id
      || 0
    qtyMap.value = {}
    imageTab.value = 'main'
    imageIndex.value = 0
    startCountdown()
  }
  catch {
    uni.showToast({ title: '商品加载失败', icon: 'none' })
  }
  finally {
    loading.value = false
  }
}

async function loadFavorite() {
  favorite.value = null
  if (!tokenStore.updateNowTime().hasLogin || !productId.value) {
    return
  }
  try {
    const list = (await getMallFavorites()) || []
    favorite.value = list.find(item => item.productId === productId.value) || null
  }
  catch {
    favorite.value = null
  }
}

function goBack() {
  const pages = getCurrentPages()
  if (pages.length > 1) {
    uni.navigateBack()
    return
  }
  uni.switchTab({ url: '/pages/index/index' })
}

function goSearch() {
  const q = (keyword.value || '').trim()
  const url = q
    ? `/pages/search/search?keyword=${encodeURIComponent(q)}`
    : '/pages/search/search'
  uni.navigateTo({ url })
}

function switchImageTab(tab: 'main' | 'spec') {
  imageTab.value = tab
  imageIndex.value = 0
}

function previewImage() {
  const urls = currentImages.value
  if (!urls.length) {
    return
  }
  uni.previewImage({ urls, current: currentImage.value || urls[0] })
}

function selectSpec(spec: IMallProductSpec) {
  selectedSpecId.value = spec.id
}

function selectUnit(unit: IMallProductUnit) {
  selectedUnitId.value = unit.id
}

function toggleInStock() {
  inStockOnly.value = !inStockOnly.value
}

function handleWarehouse() {
  const list = detail.value?.warehouses || []
  if (!list.length) {
    return
  }
  uni.showActionSheet({
    itemList: list.map(item => `${item.name}（库存${formatSoldQty(item.stock)}）`),
    success: (res) => {
      const picked = list[res.tapIndex]
      if (picked) {
        selectedWarehouseId.value = picked.id
      }
    },
  })
}

async function handleQtyChange(spec: IMallProductSpec, quantity: number) {
  const prev = Number(qtyMap.value[spec.id] || 0)
  qtyMap.value = { ...qtyMap.value, [spec.id]: quantity }
  const target = productForCart()
  if (!target) {
    return
  }
  const total = Object.values(qtyMap.value).reduce((sum, item) => sum + (Number(item) || 0), 0)
  const ok = await cart.setQuantity(target, total, { silent: true })
  if (!ok) {
    qtyMap.value = { ...qtyMap.value, [spec.id]: prev }
  }
}

async function toggleFavorite() {
  if (!tokenStore.updateNowTime().hasLogin) {
    uni.showToast({ title: '请先登录', icon: 'none' })
    return
  }
  if (!productId.value) {
    return
  }
  try {
    if (favorite.value) {
      await deleteMallFavorite(favorite.value.id)
      favorite.value = null
      uni.showToast({ title: '已取消收藏', icon: 'none' })
      return
    }
    await addMallFavorite(productId.value)
    await loadFavorite()
    uni.showToast({ title: '已收藏', icon: 'none' })
  }
  catch {
    uni.showToast({ title: '收藏失败', icon: 'none' })
  }
}

function goHome() {
  uni.switchTab({ url: '/pages/index/index' })
}

function goCart() {
  cart.goCart()
}

function shareH5() {
  const text = `${displayName.value} ${product.value?.code || ''}`.trim()
  // #ifdef H5
  if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
    navigator.clipboard.writeText(text).then(() => {
      uni.showToast({ title: '已复制商品信息', icon: 'none' })
    }).catch(() => {
      uni.showToast({ title: text, icon: 'none' })
    })
    return
  }
  // #endif
  uni.showToast({ title: '请使用右上角分享', icon: 'none' })
}

function syncNavMetrics() {
  const info = uni.getSystemInfoSync()
  statusBarHeight.value = Number(info.statusBarHeight) || 0
  try {
    const menu = uni.getMenuButtonBoundingClientRect?.()
    const left = Number(menu?.left) || 0
    const width = Number(info.windowWidth) || 0
    if (left > 0 && width > left) {
      menuRight.value = Math.max(8, width - left + 6)
    }
    else {
      menuRight.value = 8
    }
  }
  catch {
    menuRight.value = 8
  }
}

onLoad((query) => {
  syncNavMetrics()
  productId.value = Number(query?.id) || 0
  void loadDetail()
  void loadFavorite()
  void cart.refresh()
})

onShow(() => {
  void loadFavorite()
  void cart.refresh()
})

onShareAppMessage(() => ({
  title: displayName.value || '商品详情',
  path: `/pages/product/detail?id=${productId.value}`,
}))

onUnload(() => {
  clearCountdown()
})
</script>

<template>
  <view class="min-h-screen bg-white pb-72px">
    <view class="fixed left-0 right-0 top-0 z-40 bg-white" :style="{ paddingTop: `${statusBarHeight}px` }">
      <view class="h-44px flex items-center pl-10px" :style="{ paddingRight: `${menuRight}px` }">
        <view
          class="h-30px w-30px flex shrink-0 items-center justify-center rounded-full border border-#dcdfe6 border-solid bg-white"
          @click="goBack"
        >
          <view class="i-carbon-chevron-left text-18px text-#303133" />
        </view>
        <view class="ml-8px h-32px flex flex-1 items-center rounded-full bg-#f2f3f5 px-10px">
          <view class="i-carbon-list shrink-0 text-16px text-#606266" @click="goSearch" />
          <view class="mx-8px h-14px w-1px shrink-0 bg-#dcdfe6" />
          <view class="i-carbon-search mr-6px shrink-0 text-14px text-#909399" />
          <input
            v-model="keyword"
            class="flex-1 text-13px"
            type="text"
            confirm-type="search"
            placeholder="商品名称/编号/条码"
            placeholder-class="text-#909399"
            @confirm="goSearch"
          >
        </view>
      </view>
    </view>
    <view :style="{ height: `${statusBarHeight + 44}px` }" />

    <view v-if="loading && !detail" class="py-80px text-center text-13px text-#909399">
      加载中...
    </view>

    <template v-else-if="detail">
      <view class="bg-white">
        <image
          v-if="currentImage"
          :src="currentImage"
          class="h-320px w-full bg-white"
          mode="aspectFit"
          @click="previewImage"
        />
        <view v-else class="h-320px w-full flex flex-col items-center justify-center bg-white text-#c0c4cc">
          <view class="i-carbon-image text-48px" />
          <text v-if="imageTab === 'spec'" class="mt-8px text-12px">
            暂无规格图
          </text>
        </view>
        <view class="flex justify-center pb-18px pt-4px">
          <view class="flex overflow-hidden rounded-full bg-#4c4c4c p-2px">
            <view
              class="rounded-full px-16px py-5px text-12px"
              :class="imageTab === 'main' ? 'bg-#d9d9d9 text-#303133' : 'text-white'"
              @click="switchImageTab('main')"
            >
              主图
            </view>
            <view
              class="rounded-full px-16px py-5px text-12px"
              :class="imageTab === 'spec' ? 'bg-#d9d9d9 text-#303133' : 'text-white'"
              @click="switchImageTab('spec')"
            >
              规格图
            </view>
          </view>
        </view>
      </view>

      <view
        v-if="seckillOn && countdown"
        class="flex h-44px items-stretch text-white"
      >
        <view class="seckill-flag relative flex items-center bg-#ff4e6a px-14px text-16px font-medium">
          限时特价
        </view>
        <view class="flex flex-1 items-center justify-end bg-#ff9a4a px-12px text-12px">
          <text>距结束还剩 </text>
          <text class="ml-4px font-medium">
            {{ countdown }}
          </text>
        </view>
      </view>

      <view class="px-12px pt-12px">
        <view class="flex items-start">
          <image
            v-if="thumbUrl"
            :src="thumbUrl"
            class="h-44px w-44px shrink-0 rounded-6px bg-#f7f8fa"
            mode="aspectFill"
          />
          <view v-else class="h-44px w-44px flex shrink-0 items-center justify-center rounded-6px bg-#f7f8fa">
            <view class="i-carbon-image text-18px text-#dcdfe6" />
          </view>
          <view class="ml-10px min-w-0 flex-1">
            <view class="flex items-start justify-between">
              <view class="flex items-baseline text-#f43f3f">
                <text class="text-18px font-bold">
                  ¥{{ formatDetailPrice(displayPrice) }}
                </text>
                <text v-if="unitName" class="text-13px">
                  /{{ unitName }}
                </text>
              </view>
              <text class="shrink-0 text-12px text-#909399">
                已售{{ salesText }}
              </text>
            </view>
            <view class="mt-4px text-13px text-#303133">
              已选：{{ selectedLabel }}
            </view>
          </view>
        </view>

        <view class="mt-12px flex items-start justify-between">
          <view class="min-w-0 pr-12px text-16px text-#303133 font-medium leading-22px">
            {{ displayName }}
          </view>
          <!-- #ifdef MP-WEIXIN -->
          <button class="share-btn share-pill" open-type="share">
            <view class="i-carbon-send mr-2px text-13px" />
            分享
          </button>
          <!-- #endif -->
          <!-- #ifndef MP-WEIXIN -->
          <view class="share-pill" @click="shareH5">
            <view class="i-carbon-send mr-2px text-13px" />
            分享
          </view>
          <!-- #endif -->
        </view>
        <view class="mt-6px text-13px text-#909399">
          编号：{{ product?.code || '--' }}
        </view>
      </view>

      <view class="mt-12px flex items-center justify-between border-#f2f3f5 border-b border-t border-solid px-12px py-14px" @click="handleWarehouse">
        <text class="text-14px text-#8c8c8c">
          发货仓库
        </text>
        <view class="flex items-center text-14px text-#303133">
          <text>{{ warehouseLabel }}</text>
          <view class="i-carbon-chevron-right ml-2px text-14px text-#c0c4cc" />
        </view>
      </view>

      <view class="px-12px pt-14px">
        <view class="flex items-center justify-between">
          <text class="text-14px text-#303133 font-medium">
            单位
          </text>
          <view class="flex items-center" @click="toggleInStock">
            <view
              class="mr-6px h-16px w-16px flex items-center justify-center rounded-2px border border-solid"
              :class="inStockOnly ? 'border-primary bg-primary' : 'border-#dcdfe6 bg-white'"
            >
              <view v-if="inStockOnly" class="i-carbon-checkmark text-12px text-white" />
            </view>
            <text class="text-13px text-#303133">
              仅看有货
            </text>
          </view>
        </view>
        <view class="mt-10px flex flex-wrap">
          <view
            v-for="unit in unitOptions"
            :key="unit.id"
            class="mb-8px mr-8px rounded-4px px-14px py-6px text-13px"
            :class="selectedUnitId === unit.id ? 'bg-#e8f1ff text-#3b82f6' : 'bg-#f5f6f8 text-#303133'"
            @click="selectUnit(unit)"
          >
            {{ unit.name }}
          </view>
        </view>
      </view>

      <view class="px-12px pt-8px pb-16px">
        <text class="text-14px text-#303133 font-medium">
          规格
        </text>
        <view v-if="!displaySpecs.length" class="py-20px text-center text-13px text-#909399">
          暂无有货规格
        </view>
        <view
          v-for="spec in displaySpecs"
          :key="spec.id || spec.specValue"
          class="flex items-center justify-between border-#f2f3f5 border-b border-solid py-12px"
          @click="selectSpec(spec)"
        >
          <view class="min-w-0 flex-1 pr-12px">
            <view class="text-14px text-#303133">
              {{ spec.specValue }}
            </view>
            <view class="mt-6px text-14px text-#f43f3f">
              <text>¥{{ formatDetailPrice(spec.price || 0) }}</text>
              <text v-if="spec.unit">
                /{{ spec.unit }}
              </text>
            </view>
            <view class="mt-2px text-12px text-#909399">
              {{ formatRemainStock(spec.stock || 0, spec.unit) }}
            </view>
          </view>
          <MallQtyStepper
            :model-value="qtyMap[spec.id] || 0"
            :max="product?.noAvailableStockControl ? 0 : (Number(spec.stock) || 0)"
            :disabled="!product?.noAvailableStockControl && !(Number(spec.stock) || 0)"
            size="sm"
            @change="(value: number) => handleQtyChange(spec, value)"
          />
        </view>
      </view>
    </template>

    <view class="fixed bottom-0 left-0 right-0 z-40 flex items-center border-#eee border-t border-solid bg-white px-8px pb-safe">
      <view class="h-52px flex flex-1 flex-col items-center justify-center" @click="goHome">
        <view class="i-carbon-home text-20px text-#303133" />
        <text class="mt-2px text-11px text-#303133">
          商城首页
        </text>
      </view>
      <view class="h-52px flex flex-1 flex-col items-center justify-center" @click="toggleFavorite">
        <view v-if="favorited" class="i-carbon-star-filled text-20px text-#f6b100" />
        <view v-else class="i-carbon-star text-20px text-#303133" />
        <text class="mt-2px text-11px text-#303133">
          收藏
        </text>
      </view>
      <view class="relative h-52px flex flex-1 flex-col items-center justify-center" @click="goCart">
        <view class="i-carbon-shopping-cart text-20px text-#303133" />
        <view
          v-if="cartCount > 0"
          class="absolute right-18px top-4px min-w-16px rounded-full bg-#f43f3f px-4px text-center text-10px text-white leading-16px"
        >
          {{ cartCount > 99 ? '99+' : cartCount }}
        </view>
        <text class="mt-2px text-11px text-#303133">
          购物车
        </text>
      </view>
    </view>
  </view>
</template>

<style scoped>
.share-btn {
  margin: 0;
}
.share-btn::after {
  border: none;
}
.share-pill {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  height: 28px;
  padding: 0 10px;
  border-radius: 14px;
  background: #eef2ff;
  color: #5b7cff;
  font-size: 12px;
  line-height: 28px;
}
.seckill-flag::after {
  content: '';
  position: absolute;
  top: 0;
  right: -12px;
  border-top: 22px solid #ff4e6a;
  border-bottom: 22px solid #ff4e6a;
  border-right: 12px solid transparent;
}
.pb-safe {
  padding-bottom: env(safe-area-inset-bottom);
}
</style>
