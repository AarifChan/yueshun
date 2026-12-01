<script lang="ts" setup>
import type { ICategoryTreeNode } from '@/api/types/mall'
import { resolveFileUrl } from '@/utils'

const props = withDefaults(defineProps<{
  categories: ICategoryTreeNode[]
  /** 每行个数 */
  column?: number
}>(), {
  column: 4,
})

const emit = defineEmits<{
  (e: 'select', category: ICategoryTreeNode): void
}>()

const gridStyle = computed(() => ({
  gridTemplateColumns: `repeat(${props.column}, 1fr)`,
}))

function imageOf(cat: ICategoryTreeNode) {
  return resolveFileUrl(cat.image)
}
</script>

<template>
  <view class="mx-3 mt-3 rounded-10px bg-white px-2 py-4">
    <view class="grid gap-y-4" :style="gridStyle">
      <view
        v-for="cat in categories"
        :key="cat.id"
        class="flex flex-col items-center"
        @click="emit('select', cat)"
      >
        <image
          v-if="imageOf(cat)"
          :src="imageOf(cat)"
          class="h-52px w-52px rounded-8px"
          mode="aspectFill"
        />
        <view v-else class="h-52px w-52px flex items-center justify-center rounded-8px bg-#f2f3f5">
          <view class="i-carbon-image text-24px text-#c0c4cc" />
        </view>
        <text class="mt-1 max-w-full truncate px-1 text-12px text-#303133">
          {{ cat.name }}
        </text>
      </view>
    </view>
    <view v-if="!categories.length" class="py-6 text-center text-12px text-#909399">
      暂无分类
    </view>
  </view>
</template>
