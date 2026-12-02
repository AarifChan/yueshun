<script lang="ts" setup>
import type { ICategoryTreeNode } from '@/api/types/mall'
import { getCategoryTree } from '@/api/mall'
import MallSearchBar from '@/components/mall/MallSearchBar.vue'
import { LOGIN_PAGE } from '@/router/config'
import { useTokenStore } from '@/store/token'
import { resolveFileUrl } from '@/utils'
import { buildCategoryPanel } from '@/utils/categoryTree'

defineOptions({
  name: 'CategoryPage',
})
definePage({
  style: {
    navigationBarTitleText: '商品分类',
  },
})

const categories = ref<ICategoryTreeNode[]>([])
const current = ref(0)
const loading = ref(false)

/** 当前选中的一级分类 */
const activeCategory = computed<ICategoryTreeNode | undefined>(() => categories.value[current.value])

const panel = computed(() => buildCategoryPanel(activeCategory.value))

async function loadCategories() {
  loading.value = true
  try {
    categories.value = await getCategoryTree()
  }
  catch {
    categories.value = []
  }
  finally {
    loading.value = false
  }
}

/** 切换左侧分类，右侧内容跟随刷新 */
function selectCategory(index: number) {
  current.value = index
}

const tokenStore = useTokenStore()
const isLoggedIn = computed(() => tokenStore.updateNowTime().hasLogin)

function goLogin(redirect = '/pages/category/category') {
  uni.navigateTo({ url: `${LOGIN_PAGE}?redirect=${encodeURIComponent(redirect)}` })
}

function goProductList(cat?: ICategoryTreeNode) {
  const url = cat
    ? `/pages/search/search?categoryId=${cat.id}&categoryName=${encodeURIComponent(cat.name)}`
    : '/pages/search/search'
  if (!isLoggedIn.value) {
    goLogin(url)
    return
  }
  uni.navigateTo({ url })
}

function handleSearchClick() {
  // 顶部搜索进入「商品搜索」页，不直接进商品列表
  uni.navigateTo({ url: '/pages/search/hot' })
}

/** 左侧列表图标：进入当前一级分类的商品列表（仓库暂无独立筛选页） */
function handleFilterEntry() {
  goProductList(activeCategory.value)
}

function imageOf(cat?: ICategoryTreeNode) {
  return resolveFileUrl(cat?.image)
}

onLoad(loadCategories)
onShow(() => {
  // tab 页有缓存，从登录页回来后要刷新底栏显示
  tokenStore.updateNowTime()
})
</script>

<template>
  <!-- 自定义 tabbar 为 fixed 定位（高 50px），底部留出空间 -->
  <view class="box-border h-screen flex flex-col bg-white" :class="isLoggedIn ? 'pb-50px' : 'pb-98px'">
    <MallSearchBar @click="handleSearchClick" @filter="handleFilterEntry" />

    <view class="min-h-0 flex flex-1">
      <!-- 左侧一级分类：灰底，选中白底蓝字 + 左侧蓝条，长名称换行 -->
      <scroll-view
        scroll-y
        class="h-full w-88px shrink-0 bg-#f5f6f8"
        :scroll-into-view="categories.length ? `cat-${categories[current]?.id}` : ''"
        scroll-with-animation
      >
        <view
          v-for="(cat, index) in categories"
          :id="`cat-${cat.id}`"
          :key="cat.id"
          class="relative box-border px-6px py-12px text-center text-13px leading-18px"
          :class="index === current ? 'bg-white font-bold text-primary' : 'bg-#f5f6f8 text-#303133'"
          @click="selectCategory(index)"
        >
          <view
            v-if="index === current"
            class="absolute bottom-8px left-0 top-8px w-3px rounded-r-full bg-primary"
          />
          <text class="block">
            {{ cat.name }}
          </text>
        </view>
        <view v-if="!loading && !categories.length" class="px-2 py-8 text-center text-12px text-#909399">
          暂无分类
        </view>
      </scroll-view>

      <!-- 右侧：全部商品入口 + 按树深度渲染的二级分组 / 网格 -->
      <scroll-view
        v-if="activeCategory"
        :key="activeCategory.id"
        scroll-y
        class="h-full min-w-0 flex-1 bg-white"
      >
        <view class="flex items-center justify-between px-12px py-14px" @click="goProductList(activeCategory)">
          <text class="text-14px text-#303133 font-bold">
            全部{{ activeCategory.name }}商品
          </text>
          <view class="i-carbon-chevron-right text-16px text-#c0c4cc" />
        </view>

        <template v-if="panel.mode === 'grouped'">
          <view v-for="section in panel.sections" :key="section.category.id" class="px-12px pb-16px">
            <view class="mb-12px flex items-center justify-between" @click="goProductList(section.category)">
              <view class="min-w-0 flex flex-1 items-center">
                <image
                  v-if="imageOf(section.category)"
                  :src="imageOf(section.category)"
                  class="mr-8px h-20px w-20px shrink-0 rounded-4px bg-#f5f6f8"
                  mode="aspectFit"
                />
                <view
                  v-else
                  class="mr-8px h-20px w-20px flex shrink-0 items-center justify-center rounded-4px bg-#f5f6f8"
                >
                  <view class="i-carbon-image text-12px text-#dcdfe6" />
                </view>
                <text class="truncate text-14px text-#303133 font-bold">
                  {{ section.category.name }}
                </text>
              </view>
              <view class="i-carbon-chevron-right shrink-0 text-16px text-#c0c4cc" />
            </view>

            <view v-if="section.children.length" class="grid grid-cols-3 gap-x-8px gap-y-14px">
              <view
                v-for="child in section.children"
                :key="child.id"
                class="flex flex-col items-center"
                @click="goProductList(child)"
              >
                <image
                  v-if="imageOf(child)"
                  :src="imageOf(child)"
                  class="h-70px w-70px rounded-6px bg-#f7f8fa"
                  mode="aspectFit"
                />
                <view
                  v-else
                  class="h-70px w-70px flex items-center justify-center rounded-6px bg-#f7f8fa"
                >
                  <view class="i-carbon-image text-24px text-#dcdfe6" />
                </view>
                <text class="mt-6px w-full text-center text-12px text-#303133 leading-16px">
                  {{ child.name }}
                </text>
              </view>
            </view>
          </view>
        </template>

        <view v-else-if="panel.cards.length" class="grid grid-cols-3 gap-x-8px gap-y-14px px-12px pb-6">
          <view
            v-for="child in panel.cards"
            :key="child.id"
            class="flex flex-col items-center"
            @click="goProductList(child)"
          >
            <image
              v-if="imageOf(child)"
              :src="imageOf(child)"
              class="h-70px w-70px rounded-6px bg-#f7f8fa"
              mode="aspectFit"
            />
            <view
              v-else
              class="h-70px w-70px flex items-center justify-center rounded-6px bg-#f7f8fa"
            >
              <view class="i-carbon-image text-24px text-#dcdfe6" />
            </view>
            <text class="mt-6px w-full text-center text-12px text-#303133 leading-16px">
              {{ child.name }}
            </text>
          </view>
        </view>
        <view v-else class="py-20 text-center text-12px text-#909399">
          该分类下暂无子分类
        </view>
      </scroll-view>
    </view>

    <view
      v-if="!isLoggedIn"
      class="fixed left-0 right-0 z-20 flex items-center justify-between bg-#2c2c2c px-12px py-8px"
      style="bottom: 50px"
    >
      <text class="min-w-0 flex-1 pr-12px text-13px text-white leading-18px">
        登录查看专属价格及下单订货
      </text>
      <view
        class="h-32px flex shrink-0 items-center rounded-full bg-primary px-16px"
        @click="goLogin('/pages/category/category')"
      >
        <text class="text-13px text-white">
          登录
        </text>
      </view>
    </view>
  </view>
</template>
