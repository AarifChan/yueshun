<script lang="ts" setup>
import type { IMallProduct } from '@/api/types/mall'
import { resolveFileUrl } from '@/utils'
import { mallProductFont } from '@/utils/mallFontSize'

const props = withDefaults(defineProps<{
  product: IMallProduct
  /** home：首页原样；list：商品列表（特价角标 + 剩余/已售文案） */
  variant?: 'home' | 'list'
  layout?: 'grid' | 'list'
}>(), {
  variant: 'home',
  layout: 'grid',
})

const emit = defineEmits<{
  (e: 'click', product: IMallProduct): void
  (e: 'add', product: IMallProduct): void
}>()

/** 商城展示名，空则回退商品名 */
const displayName = computed(() => props.product.mallName || props.product.name)

const rawPrice = computed(() => Number(props.product.purchasePrice) > 0 ? Number(props.product.purchasePrice) : 0)

/** 首页售价保持两位小数 */
const price = computed(() => rawPrice.value.toFixed(2))

/** 列表页价格：整数不加小数，贴近「¥0/支」这类展示 */
const listPrice = computed(() => {
  const p = rawPrice.value
  return Number.isInteger(p) ? String(p) : p.toFixed(2)
})

const imageUrl = computed(() => resolveFileUrl(props.product.image))

const specText = computed(() => {
  const parts = [props.product.specification, props.product.unit].filter(Boolean)
  return parts.join(' / ')
})

function formatQty(value: number) {
  if (!Number.isFinite(value)) {
    return '0'
  }
  const rounded = Math.round(value * 10000) / 10000
  if (Number.isInteger(rounded)) {
    return String(rounded)
  }
  return String(rounded)
}

/** 仅商品本身带「特价」标签或专题时显示 */
const isSpecial = computed(() => {
  if (props.product.topicCategory === '特价') {
    return true
  }
  return (props.product.tags || []).some(tag => tag === '特价' || tag.includes('特价'))
})

const listMeta = computed(() => {
  const unit = props.product.unit || ''
  const stock = `剩余${formatQty(props.product.totalStock || 0)}${unit}`
  const sold = `已售${formatQty(props.product.salesQty || 0)}`
  return [props.product.specification, stock, sold].filter(Boolean).join(' ')
})
</script>

<template>
  <!-- 商品列表：横向列表布局 -->
  <view
    v-if="variant === 'list' && layout === 'list'"
    class="flex items-stretch bg-white px-3 py-3"
    @click="emit('click', product)"
  >
    <image
      v-if="imageUrl"
      :src="imageUrl"
      class="h-88px w-88px shrink-0 rounded-6px bg-#f7f8fa"
      mode="aspectFill"
    />
    <view v-else class="h-88px w-88px flex shrink-0 items-center justify-center rounded-6px bg-#f7f8fa">
      <view class="i-carbon-image text-28px text-#dcdfe6" />
    </view>
    <view class="ml-2 min-w-0 flex flex-1 flex-col">
      <view class="line-clamp-2 text-#303133" :class="mallProductFont.name">
        <text v-if="isSpecial" class="mr-4px rounded-2px bg-#f56c6c px-4px py-1px text-10px text-white leading-14px">
          特价
        </text>
        <text>{{ displayName }}</text>
      </view>
      <view class="mt-4px truncate text-#909399" :class="mallProductFont.meta">
        {{ listMeta }}
      </view>
      <view class="mt-auto flex items-end justify-between">
        <view class="flex items-baseline text-primary">
          <text class="font-bold" :class="mallProductFont.price">
            ¥{{ listPrice }}
          </text>
          <text v-if="product.unit" class="text-#909399" :class="mallProductFont.unit">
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
    </view>
  </view>

  <!-- 商品列表：两列卡片 -->
  <view
    v-else-if="variant === 'list'"
    class="overflow-hidden rounded-10px bg-white"
    @click="emit('click', product)"
  >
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
      <view class="line-clamp-2 text-#303133" :class="mallProductFont.name">
        <text v-if="isSpecial" class="mr-4px rounded-2px bg-#f56c6c px-4px py-1px text-10px text-white leading-14px">
          特价
        </text>
        <text>{{ displayName }}</text>
      </view>
      <view class="mt-4px truncate text-#909399" :class="mallProductFont.meta">
        {{ listMeta }}
      </view>
      <view class="mt-1 flex items-end justify-between">
        <view class="flex items-baseline text-primary">
          <text class="font-bold" :class="mallProductFont.price">
            ¥{{ listPrice }}
          </text>
          <text v-if="product.unit" class="text-#909399" :class="mallProductFont.unit">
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
    </view>
  </view>

  <!-- 首页原有卡片，保持不变 -->
  <view v-else class="overflow-hidden rounded-10px bg-white" @click="emit('click', product)">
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
      <view class="line-clamp-2 text-#303133" :class="mallProductFont.name">
        {{ displayName }}
      </view>
      <view v-if="specText" class="mt-1 truncate text-#909399" :class="mallProductFont.spec">
        {{ specText }}
      </view>
      <view class="mt-1 flex items-end justify-between">
        <view class="flex items-baseline text-primary">
          <text :class="mallProductFont.priceSymbol">
            ¥
          </text>
          <text class="font-bold" :class="mallProductFont.price">
            {{ price }}
          </text>
          <text v-if="product.unit" class="ml-1 text-#909399" :class="mallProductFont.unit">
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
      <view class="mt-1 flex items-center justify-between text-#909399" :class="mallProductFont.meta">
        <text>已售 {{ product.salesQty || 0 }}</text>
        <text :class="product.totalStock > 0 ? '' : 'text-#f56c6c'">
          {{ product.totalStock > 0 ? `库存 ${product.totalStock}` : '缺货' }}
        </text>
      </view>
    </view>
  </view>
</template>
