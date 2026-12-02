<script lang="ts" setup>
import type { ICategoryTreeNode, IMallBrand, IMallProduct, IMallProductQuery } from '@/api/types/mall'
import { getCategoryTree, getMallBrands, getMallProductPage } from '@/api/mall'
import { LOGIN_PAGE } from '@/router/config'
import MallSearchBar from '@/components/mall/MallSearchBar.vue'
import MallSpecSheet from '@/components/mall/MallSpecSheet.vue'
import { useMallCart } from '@/hooks/useMallCart'
import { useTokenStore } from '@/store/token'
import { buildCategoryPickerOptions, findCategoryNode } from '@/utils/categoryTree'
import ProductGrid from '../index/components/ProductGrid.vue'

defineOptions({
  name: 'SearchPage',
})
definePage({
  style: {
    navigationBarTitleText: '商品列表',
    enablePullDownRefresh: true,
  },
})

const keyword = ref('')
const categoryId = ref(0)
const categoryName = ref('')
const brandId = ref(0)
const brandName = ref('全部品牌')
const stockStatus = ref<'' | 'in' | 'out'>('')
const layout = ref<'grid' | 'list'>('grid')
const panel = ref<'' | 'sort' | 'category' | 'brand' | 'filter'>('')

const sortOptions = [
  { key: 'default', label: '默认', orderBy: 'mallSortWeight' as const, order: 'desc' as const },
  { key: 'new', label: '新品', orderBy: 'createdAt' as const, order: 'desc' as const },
  { key: 'hot', label: '热卖', orderBy: 'salesQty' as const, order: 'desc' as const },
  { key: 'name', label: '名称', orderBy: 'name' as const, order: 'asc' as const },
  { key: 'code', label: '编号', orderBy: 'code' as const, order: 'asc' as const },
] as const
const sortKey = ref<(typeof sortOptions)[number]['key']>('default')
const currentSort = computed(() => sortOptions.find(item => item.key === sortKey.value) || sortOptions[0])

const categoryTree = ref<ICategoryTreeNode[]>([])
const categoryOptions = computed(() => buildCategoryPickerOptions(categoryTree.value, categoryId.value))
const brands = ref<IMallBrand[]>([])

const products = ref<IMallProduct[]>([])
const page = ref(1)
const total = ref(0)
const loading = ref(false)
const pageSize = 10
const finished = computed(() => products.value.length >= total.value)
const { count: cartCount, refresh: refreshCart, goCart } = useMallCart()
const specSheetVisible = ref(false)
const specSheetProductId = ref(0)

function handleAddCart(product: IMallProduct) {
  if (!product?.id) {
    return
  }
  specSheetProductId.value = product.id
  specSheetVisible.value = true
}
const stockLabel = computed(() => {
  if (stockStatus.value === 'in') {
    return '有货'
  }
  if (stockStatus.value === 'out') {
    return '缺货'
  }
  return '全部'
})

const categoryLabel = computed(() => categoryName.value || '全部分类')

function togglePanel(name: typeof panel.value) {
  panel.value = panel.value === name ? '' : name
}

async function loadCategories() {
  try {
    categoryTree.value = await getCategoryTree()
    syncCategoryName()
  }
  catch {
    categoryTree.value = []
  }
}

function syncCategoryName() {
  if (!categoryId.value) {
    if (!categoryName.value) {
      categoryName.value = ''
    }
    return
  }
  const node = findCategoryNode(categoryTree.value, categoryId.value)
  if (node) {
    categoryName.value = node.name
  }
}

async function loadBrands() {
  try {
    const res = await getMallBrands()
    brands.value = (res.list || []).filter(item => item.status !== 0)
  }
  catch {
    brands.value = []
  }
}

function sortQuery(): Pick<IMallProductQuery, 'orderBy' | 'order'> {
  const item = currentSort.value
  return { orderBy: item.orderBy, order: item.order }
}

const tokenStore = useTokenStore()
function isLoggedIn() {
  return tokenStore.updateNowTime().hasLogin
}

function productListRedirect() {
  const query: string[] = []
  if (categoryId.value) {
    query.push(`categoryId=${categoryId.value}`)
  }
  if (categoryName.value) {
    query.push(`categoryName=${encodeURIComponent(categoryName.value)}`)
  }
  if (keyword.value) {
    query.push(`keyword=${encodeURIComponent(keyword.value)}`)
  }
  const path = query.length ? `/pages/search/search?${query.join('&')}` : '/pages/search/search'
  return `${LOGIN_PAGE}?redirect=${encodeURIComponent(path)}`
}

function goLoginForProducts() {
  uni.navigateTo({ url: productListRedirect() })
}

async function loadProducts(reset = false) {
  if (!isLoggedIn()) {
    products.value = []
    total.value = 0
    goLoginForProducts()
    return
  }
  if (loading.value && !reset) {
    return
  }
  if (reset) {
    page.value = 1
    products.value = []
    total.value = 0
  }
  loading.value = true
  try {
    const res = await getMallProductPage({
      page: page.value,
      pageSize,
      keyword: keyword.value || undefined,
      categoryId: categoryId.value || undefined,
      brandId: brandId.value || undefined,
      stockStatus: stockStatus.value || undefined,
      ...sortQuery(),
    })
    total.value = res.total
    products.value = reset ? (res.list || []) : [...products.value, ...(res.list || [])]
    page.value += 1
  }
  finally {
    loading.value = false
  }
}

function handleSearch() {
  panel.value = ''
  loadProducts(true)
}

function handleSort(key: typeof sortKey.value) {
  sortKey.value = key
  panel.value = ''
  loadProducts(true)
}

function handleSelectCategory(option: { id: number, name: string }) {
  categoryId.value = option.id
  categoryName.value = option.name.replace(/^全部/, '').replace(/商品$/, '')
  const node = findCategoryNode(categoryTree.value, option.id)
  if (node) {
    categoryName.value = node.name
  }
  panel.value = ''
  loadProducts(true)
}

function handleSelectBrand(id: number, name: string) {
  brandId.value = id
  brandName.value = name
  panel.value = ''
  loadProducts(true)
}

function handleStock(status: '' | 'in' | 'out') {
  stockStatus.value = status
  panel.value = ''
  loadProducts(true)
}

function handleProductClick(product: IMallProduct) {
  if (!product?.id) {
    return
  }
  uni.navigateTo({
    url: `/pages/product/detail?id=${product.id}`,
  })
}

function handleFilterIcon() {
  togglePanel('filter')
}

onLoad(async (query) => {
  if (query?.keyword) {
    keyword.value = decodeURIComponent(query.keyword)
  }
  if (query?.categoryId) {
    categoryId.value = Number(query.categoryId) || 0
  }
  if (query?.categoryName) {
    categoryName.value = decodeURIComponent(query.categoryName)
  }
  if (query?.title && !categoryName.value) {
    categoryName.value = decodeURIComponent(query.title)
  }
  if (!isLoggedIn()) {
    products.value = []
    total.value = 0
    goLoginForProducts()
    return
  }
  await loadCategories()
  loadBrands()
  await loadProducts(true)
})

onShow(() => {
  if (isLoggedIn()) {
    refreshCart()
  }
})

onPullDownRefresh(async () => {
  try {
    if (isLoggedIn()) {
      await loadProducts(true)
    }
  }
  finally {
    uni.stopPullDownRefresh()
  }
})

onReachBottom(() => {
  if (isLoggedIn() && !loading.value && !finished.value) {
    loadProducts()
  }
})
</script>

<template>
  <view class="min-h-screen bg-#f5f6f8 pb-80px">
    <view class="sticky top-0 z-20 bg-white">
      <MallSearchBar
        v-model:keyword="keyword"
        editable
        show-layout-toggle
        :layout="layout"
        @search="handleSearch"
        @filter="handleFilterIcon"
        @toggle-layout="layout = layout === 'grid' ? 'list' : 'grid'"
      />

      <view class="flex items-center px-2 pb-2 text-13px text-#303133">
        <view class="flex flex-1 items-center justify-center" @click="togglePanel('sort')">
          <text :class="sortKey !== 'default' ? 'text-primary' : ''">
            {{ currentSort.label }}
          </text>
          <view class="i-carbon-chevron-down ml-2px text-12px text-#c0c4cc" />
        </view>
        <view class="min-w-0 flex flex-1 items-center justify-center" @click="togglePanel('category')">
          <text class="max-w-72px truncate" :class="categoryId ? 'text-primary' : ''">
            {{ categoryLabel }}
          </text>
          <view class="i-carbon-chevron-down ml-2px shrink-0 text-12px text-#c0c4cc" />
        </view>
        <view class="min-w-0 flex flex-1 items-center justify-center" @click="togglePanel('brand')">
          <text class="max-w-72px truncate" :class="brandId ? 'text-primary' : ''">
            {{ brandName }}
          </text>
          <view class="i-carbon-chevron-down ml-2px shrink-0 text-12px text-#c0c4cc" />
        </view>
        <view class="flex flex-1 items-center justify-center" @click="togglePanel('filter')">
          <text :class="stockStatus ? 'text-primary' : ''">
            筛选
          </text>
          <view class="i-carbon-filter ml-2px text-12px" :class="stockStatus ? 'text-primary' : 'text-#909399'" />
        </view>
      </view>
    </view>

    <view v-if="panel" class="fixed inset-0 z-30" @click="panel = ''">
      <view class="absolute bottom-0 left-0 right-0 top-88px bg-black/40" />
      <view class="absolute left-0 right-0 top-88px max-h-60vh overflow-hidden rounded-b-12px bg-white" @click.stop>
        <scroll-view v-if="panel === 'sort'" scroll-y class="max-h-60vh">
          <view
            v-for="item in sortOptions"
            :key="item.key"
            class="flex items-center justify-between px-4 py-3 text-14px"
            :class="sortKey === item.key ? 'text-primary' : 'text-#303133'"
            @click="handleSort(item.key)"
          >
            <text>{{ item.label }}</text>
            <view v-if="sortKey === item.key" class="i-carbon-checkmark text-16px text-primary" />
          </view>
        </scroll-view>

        <scroll-view v-else-if="panel === 'category'" scroll-y class="max-h-60vh">
          <view
            v-if="!categoryOptions.length"
            class="px-4 py-6 text-center text-12px text-#909399"
          >
            暂无分类
          </view>
          <view
            v-for="item in categoryOptions"
            :key="item.id"
            class="flex items-center px-4 py-3 text-14px"
            :class="categoryId === item.id ? 'text-primary' : 'text-#303133'"
            :style="{ paddingLeft: `${12 + (item.level - 1) * 14}px` }"
            @click="handleSelectCategory(item)"
          >
            <text class="flex-1">
              {{ item.name }}
            </text>
            <view v-if="categoryId === item.id" class="i-carbon-checkmark text-16px text-primary" />
          </view>
        </scroll-view>

        <scroll-view v-else-if="panel === 'brand'" scroll-y class="max-h-60vh">
          <view
            class="flex items-center justify-between px-4 py-3 text-14px"
            :class="brandId === 0 ? 'text-primary' : 'text-#303133'"
            @click="handleSelectBrand(0, '全部品牌')"
          >
            <text>全部品牌</text>
            <view v-if="brandId === 0" class="i-carbon-checkmark text-16px text-primary" />
          </view>
          <view
            v-for="item in brands"
            :key="item.id"
            class="flex items-center justify-between px-4 py-3 text-14px"
            :class="brandId === item.id ? 'text-primary' : 'text-#303133'"
            @click="handleSelectBrand(item.id, item.name)"
          >
            <text>{{ item.name }}</text>
            <view v-if="brandId === item.id" class="i-carbon-checkmark text-16px text-primary" />
          </view>
          <view v-if="!brands.length" class="px-4 pb-4 text-center text-12px text-#909399">
            暂无品牌数据
          </view>
        </scroll-view>

        <view v-else class="px-4 py-3">
          <view class="mb-2 text-13px text-#909399">
            库存
          </view>
          <view class="flex flex-wrap gap-2 pb-3">
            <view
              v-for="item in [
                { value: '', label: '全部' },
                { value: 'in', label: '有货' },
                { value: 'out', label: '缺货' },
              ]"
              :key="item.label"
              class="rounded-full px-14px py-6px text-13px"
              :class="stockStatus === item.value ? 'bg-#e8f0fc text-primary' : 'bg-#f5f6f8 text-#303133'"
              @click="handleStock(item.value as '' | 'in' | 'out')"
            >
              {{ item.label }}
            </view>
          </view>
        </view>
      </view>
    </view>

    <view class="mt-2">
      <ProductGrid
        :products="products"
        :loading="loading"
        :finished="finished"
        variant="list"
        :layout="layout"
        empty-text="没有找到相关商品"
        @click="handleProductClick"
        @add="handleAddCart"
      />
    </view>

    <view
      class="fixed bottom-24px left-16px z-20 flex items-center rounded-full bg-#303133 px-16px py-10px text-white shadow-lg"
      @click="goCart"
    >
      <view class="i-carbon-shopping-cart mr-6px text-16px" />
      <text class="text-13px">
        购物车 · {{ cartCount }}
      </text>
    </view>
      <MallSpecSheet v-model:visible="specSheetVisible" :product-id="specSheetProductId" />
  </view>
</template>
