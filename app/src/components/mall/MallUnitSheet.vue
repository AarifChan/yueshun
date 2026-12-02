<script lang="ts" setup>
import type { IMallProductUnit } from '@/api/types/mall'
import { unitSheetLabel } from '@/utils/mallProductDetail'

const props = defineProps<{
  visible: boolean
  units: IMallProductUnit[]
  currentId?: number
  baseName?: string
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
  (e: 'select', unit: IMallProductUnit): void
}>()

function close() {
  emit('update:visible', false)
}

function pick(unit: IMallProductUnit) {
  emit('select', unit)
  close()
}

function labelOf(unit: IMallProductUnit) {
  return unitSheetLabel(unit, props.baseName || '')
}
</script>

<template>
  <view v-if="visible" class="fixed inset-0 z-50 flex flex-col bg-black/40" @click="close">
    <view class="mt-auto rounded-t-16px bg-white pb-24px pt-8px" @click.stop>
      <view class="py-16px text-center text-16px text-#303133 font-medium">
        选择单位
      </view>
      <view
        v-for="unit in units"
        :key="unit.id || unit.name"
        class="py-14px text-center text-16px"
        :class="currentId === unit.id ? 'text-primary' : 'text-#303133'"
        @click="pick(unit)"
      >
        {{ labelOf(unit) }}
      </view>
      <view class="mt-8px py-16px text-center text-16px text-#303133" @click="close">
        取消
      </view>
    </view>
  </view>
</template>
