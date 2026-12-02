<script lang="ts" setup>
import { LOGIN_PAGE } from '@/router/config'
import { useTokenStore } from '@/store/token'
import { HOT_SEARCH_KEYWORDS } from './hot-keywords'

defineOptions({
  name: 'ProductSearchPage',
})
definePage({
  style: {
    navigationBarTitleText: '商品搜索',
  },
})

const keyword = ref('')
const tokenStore = useTokenStore()

function isLoggedIn() {
  return tokenStore.updateNowTime().hasLogin
}

function goSearch(term?: string) {
  const value = (term ?? keyword.value).trim()
  if (!value) {
    return
  }
  keyword.value = value
  const listUrl = `/pages/search/search?keyword=${encodeURIComponent(value)}`
  if (!isLoggedIn()) {
    uni.navigateTo({ url: `${LOGIN_PAGE}?redirect=${encodeURIComponent(listUrl)}` })
    return
  }
  uni.navigateTo({ url: listUrl })
}
</script>

<template>
  <view class="min-h-screen bg-white px-3 pt-3">
    <view class="h-36px flex items-center border border-primary rounded-full border-solid px-12px">
      <view class="i-carbon-search mr-8px shrink-0 text-16px text-primary" />
      <input
        v-model="keyword"
        class="flex-1 text-14px"
        type="text"
        placeholder="请输入商品名称/编号/条码"
        placeholder-class="text-#909399"
        confirm-type="search"
        focus
        @confirm="goSearch()"
      >
    </view>

    <view class="mt-20px">
      <view class="mb-12px text-14px text-#303133">
        热门搜索
      </view>
      <view class="flex flex-wrap gap-10px">
        <view
          v-for="item in HOT_SEARCH_KEYWORDS"
          :key="item"
          class="rounded-full bg-#f2f3f5 px-14px py-6px text-13px text-#303133"
          @click="goSearch(item)"
        >
          {{ item }}
        </view>
      </view>
    </view>
  </view>
</template>
