<script lang="ts" setup>
import type { IMallProduct } from '@/api/types/mall'
import { getMallProductPage } from '@/api/mall'
import ProductGrid from '../index/components/ProductGrid.vue'

defineOptions({
  name: 'SearchPage',
})
definePage({
  style: {
    navigationBarTitleText: '商品搜索',
  },
})

const keyword = ref('')
const categoryId = ref(0)

const products = ref<IMallProduct[]>([])
const page = ref(1)
const total = ref(0)
const loading = ref(false)
const pageSize = 10
const finished = computed(() => products.value.length >= total.value)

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
      keyword: keyword.value || undefined,
      categoryId: categoryId.value || undefined,
    })
    total.value = res.total
    products.value = reset ? res.list : [...products.value, ...res.list]
    page.value += 1
  }
  finally {
    loading.value = false
  }
}

function handleSearch() {
  loadProducts(true)
}

function handleClear() {
  keyword.value = ''
  loadProducts(true)
}

function handleProductClick(product: IMallProduct) {
  // TODO: 商品详情页
  uni.showToast({ title: product.mallName || product.name, icon: 'none' })
}

function handleAddCart(_product: IMallProduct) {
  // TODO: 接入购物车接口
  uni.showToast({ title: '购物车功能开发中', icon: 'none' })
}

onLoad((query) => {
  if (query?.keyword) {
    keyword.value = decodeURIComponent(query.keyword)
  }
  if (query?.categoryId) {
    categoryId.value = Number(query.categoryId) || 0
  }
  if (query?.title) {
    uni.setNavigationBarTitle({ title: decodeURIComponent(query.title) })
  }
  loadProducts(true)
})

onReachBottom(() => {
  if (!finished.value) {
    loadProducts()
  }
})
</script>

<template>
  <view class="min-h-screen bg-#f5f6f8 pb-4">
    <view class="sticky top-0 z-10 flex items-center bg-white px-3 py-2">
      <view class="h-32px flex flex-1 items-center rounded-full bg-#f2f3f5 px-3">
        <view class="i-carbon-search mr-2 shrink-0 text-14px text-#909399" />
        <input
          v-model="keyword"
          class="flex-1 text-13px"
          type="text"
          placeholder="请输入商品名称/编号/条码"
          confirm-type="search"
          focus
          @confirm="handleSearch"
        >
        <view
          v-if="keyword"
          class="i-carbon-close-filled ml-2 shrink-0 text-16px text-#c0c4cc"
          @click="handleClear"
        />
      </view>
      <view class="ml-3 shrink-0 text-14px text-primary" @click="handleSearch">
        搜索
      </view>
    </view>

    <view class="mt-2">
      <ProductGrid
        :products="products"
        :loading="loading"
        :finished="finished"
        empty-text="没有找到相关商品"
        @click="handleProductClick"
        @add="handleAddCart"
      />
    </view>
  </view>
</template>
