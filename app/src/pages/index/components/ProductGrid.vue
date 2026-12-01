<script lang="ts" setup>
import type { IMallProduct } from '@/api/types/mall'
import ProductCard from './ProductCard.vue'

withDefaults(defineProps<{
  products: IMallProduct[]
  loading?: boolean
  /** 是否已加载全部 */
  finished?: boolean
  /** 空态文案 */
  emptyText?: string
}>(), {
  loading: false,
  finished: false,
  emptyText: '暂无商品',
})

const emit = defineEmits<{
  (e: 'click', product: IMallProduct): void
  (e: 'add', product: IMallProduct): void
}>()
</script>

<template>
  <view>
    <view class="grid grid-cols-2 gap-2 px-3">
      <ProductCard
        v-for="item in products"
        :key="item.id"
        :product="item"
        @click="emit('click', item)"
        @add="emit('add', item)"
      />
    </view>

    <view v-if="loading" class="py-3 text-center text-12px text-#909399">
      加载中…
    </view>
    <view v-else-if="finished && products.length" class="py-3 text-center text-12px text-#c0c4cc">
      — 到底啦 —
    </view>
    <view v-else-if="!products.length" class="py-16 text-center">
      <view class="i-carbon-cube mb-2 inline-block text-40px text-#dcdfe6" />
      <view class="text-12px text-#909399">
        {{ emptyText }}
      </view>
    </view>
  </view>
</template>
