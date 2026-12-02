<script lang="ts" setup>
import type { ICategoryTreeNode, IMallProduct, IMallProductQuery } from '@/api/types/mall'
import type { IBanner } from './components/BannerSwiper.vue'
import type { IHomeTab } from './components/HomeTabs.vue'
import { getCategoryTree, getMallProductPage } from '@/api/mall'
import BannerSwiper from './components/BannerSwiper.vue'
import CategoryGrid from './components/CategoryGrid.vue'
import HomeTabs from './components/HomeTabs.vue'
import NoticeBar from './components/NoticeBar.vue'
import ProductGrid from './components/ProductGrid.vue'
import MallSpecSheet from '@/components/mall/MallSpecSheet.vue'
import SearchBar from './components/SearchBar.vue'

defineOptions({
  name: 'Home',
})
definePage({
  // 使用 type: "home" 属性设置首页，其他页面不需要设置，默认为page
  type: 'home',
  style: {
    navigationBarTitleText: '粤顺五金供应链',
  },
})

const tabs: IHomeTab[] = [
  { key: 'home', label: '首页' },
  { key: 'bought', label: '买过' },
  { key: 'new', label: '新品' },
  { key: 'hot', label: '热卖' },
  { key: 'recommend', label: '推荐' },
]
const activeTab = ref('home')

// TODO: 等后端提供轮播图接口后改为接口获取
const banners: IBanner[] = [
  { id: 1, tag: '新品上市', title: '对讲机系列', subtitle: '全国对讲 · 支持天气预报和GPS', bg: 'linear-gradient(135deg, #5b8cff 0%, #0957DE 100%)' },
  { id: 2, tag: '热卖推荐', title: '五金工具专区', subtitle: '工地好物 · 一站购齐', bg: 'linear-gradient(135deg, #f7971e 0%, #e65d00 100%)' },
]

const categories = ref<ICategoryTreeNode[]>([])

const products = ref<IMallProduct[]>([])
const page = ref(1)
const total = ref(0)
const loading = ref(false)
const pageSize = 10
const finished = computed(() => products.value.length >= total.value)

/** 各 tab 对应的商品查询参数 */
function tabQuery(): Partial<IMallProductQuery> {
  switch (activeTab.value) {
    case 'new':
      return { orderBy: 'createdAt', order: 'desc' }
    case 'hot':
      return { orderBy: 'salesQty', order: 'desc' }
    case 'recommend':
      return { topicCategory: '推荐' }
    default:
      return { orderBy: 'mallSortWeight', order: 'desc' }
  }
}

async function loadProducts(reset = false) {
  if (loading.value) {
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
      ...tabQuery(),
    })
    total.value = res.total
    products.value = reset ? res.list : [...products.value, ...res.list]
    page.value += 1
  }
  finally {
    loading.value = false
  }
}

async function loadCategories() {
  try {
    const tree = await getCategoryTree()
    categories.value = tree
  }
  catch {
    categories.value = []
  }
}

function handleTabChange(key: string) {
  if (key === activeTab.value) {
    return
  }
  activeTab.value = key
  if (key !== 'bought') {
    loadProducts(true)
  }
}

function handleCategorySelect(cat: ICategoryTreeNode) {
  uni.navigateTo({
    url: `/pages/search/search?categoryId=${cat.id}&title=${encodeURIComponent(cat.name)}`,
  })
}

function handleScan(code: string) {
  uni.navigateTo({
    url: `/pages/search/search?keyword=${encodeURIComponent(code)}`,
  })
}

function handleProductClick(product: IMallProduct) {
  if (!product?.id) {
    return
  }
  uni.navigateTo({
    url: `/pages/product/detail?id=${product.id}`,
  })
}

const specSheetVisible = ref(false)
const specSheetProductId = ref(0)

function handleAddCart(product: IMallProduct) {
  if (!product?.id) {
    return
  }
  specSheetProductId.value = product.id
  specSheetVisible.value = true
}

function handleFollow() {
  // TODO: 跳转公众号关注页
  uni.showToast({ title: '公众号关注引导开发中', icon: 'none' })
}

onLoad(() => {
  loadCategories()
  loadProducts(true)
})

onReachBottom(() => {
  if (activeTab.value !== 'bought' && !finished.value) {
    loadProducts()
  }
})

onPullDownRefresh(async () => {
  const tasks: Promise<void>[] = [loadProducts(true)]
  if (activeTab.value === 'home') {
    tasks.push(loadCategories())
  }
  await Promise.all(tasks)
  uni.stopPullDownRefresh()
})
</script>

<template>
  <view class="min-h-screen bg-#f5f6f8 pb-4">
    <!-- 顶部区域（公众号通知条 + 标签页 + 搜索栏）滚动时吸附顶端固定 -->
    <view class="sticky top-0 z-10 bg-#f5f6f8">
      <NoticeBar @follow="handleFollow" />

      <HomeTabs :tabs="tabs" :active="activeTab" @change="handleTabChange" />

      <SearchBar @scan="handleScan" />
    </view>

    <!-- 首页：轮播 + 分类 + 商品流 -->
    <template v-if="activeTab === 'home'">
      <BannerSwiper :banners="banners" />
      <CategoryGrid :categories="categories" @select="handleCategorySelect" />
      <view class="mb-2 mt-4 flex items-center justify-center">
        <view class="h-1px w-40px bg-#dcdfe6" />
        <text class="mx-2 text-14px text-#303133 font-bold">
          为你推荐
        </text>
        <view class="h-1px w-40px bg-#dcdfe6" />
      </view>
      <ProductGrid
        :products="products"
        :loading="loading"
        :finished="finished"
        @click="handleProductClick"
        @add="handleAddCart"
      />
    </template>

    <!-- 买过：需要客户身份，待商城客户体系接入 -->
    <view v-else-if="activeTab === 'bought'" class="py-20 text-center">
      <view class="i-carbon-recently-viewed mb-2 inline-block text-40px text-#dcdfe6" />
      <view class="text-13px text-#606266">
        暂无购买记录
      </view>
      <view class="mt-1 text-12px text-#909399">
        下单后这里会展示你买过的商品
      </view>
    </view>

    <!-- 新品 / 热卖 / 推荐：商品流 -->
    <template v-else>
      <view class="mt-2" />
      <ProductGrid
        :products="products"
        :loading="loading"
        :finished="finished"
        @click="handleProductClick"
        @add="handleAddCart"
      />
    </template>
      <MallSpecSheet v-model:visible="specSheetVisible" :product-id="specSheetProductId" />
  </view>
</template>
