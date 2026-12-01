<script lang="ts" setup>
import type { IMallProduct } from '@/api/types/mall'
import { resolveFileUrl } from '@/utils'

const props = defineProps<{
  product: IMallProduct
}>()

const emit = defineEmits<{
  (e: 'click', product: IMallProduct): void
  (e: 'add', product: IMallProduct): void
}>()

/** 商城展示名，空则回退商品名 */
const displayName = computed(() => props.product.mallName || props.product.name)

/** 售价：默认级别价 > 零售价 */
const price = computed(() => {
  const p = props.product.defaultPrice || props.product.retailPrice || 0
  return p.toFixed(2)
})

const imageUrl = computed(() => resolveFileUrl(props.product.image))

const specText = computed(() => {
  const parts = [props.product.specification, props.product.unit].filter(Boolean)
  return parts.join(' / ')
})
</script>

<template>
  <view class="overflow-hidden rounded-10px bg-white" @click="emit('click', product)">
    <image
      v-if="imageUrl"
      :src="imageUrl"
      class="h-160px w-full bg-#f7f8fa"
      mode="aspectFill"
    />
    <view v-else class="h-160px w-full flex items-center justify-center bg-#f7f8fa">
      <view class="i-carbon-image text-40px text-#dcdfe6" />
    </view>

    <view class="px-2 pb-2 pt-1">
      <view class="line-clamp-2 min-h-36px text-13px text-#303133 leading-18px">
        {{ displayName }}
      </view>
      <view v-if="specText" class="mt-1 truncate text-11px text-#909399">
        {{ specText }}
      </view>
      <view class="mt-1 flex items-end justify-between">
        <view class="flex items-baseline text-primary">
          <text class="text-11px">
            ¥
          </text>
          <text class="text-17px font-bold">
            {{ price }}
          </text>
          <text v-if="product.unit" class="ml-1 text-10px text-#909399">
            /{{ product.unit }}
          </text>
        </view>
        <view
          class="h-24px w-24px flex items-center justify-center rounded-full bg-primary active:opacity-80"
          @click.stop="emit('add', product)"
        >
          <view class="i-carbon-add text-14px text-white" />
        </view>
      </view>
      <view class="mt-1 flex items-center justify-between text-10px text-#909399">
        <text>已售 {{ product.salesQty || 0 }}</text>
        <text :class="product.totalStock > 0 ? '' : 'text-#f56c6c'">
          {{ product.totalStock > 0 ? `库存 ${product.totalStock}` : '缺货' }}
        </text>
      </view>
    </view>
  </view>
</template>
