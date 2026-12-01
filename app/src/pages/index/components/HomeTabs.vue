<script lang="ts" setup>
export interface IHomeTab {
  key: string
  label: string
}

defineProps<{
  tabs: IHomeTab[]
  active: string
}>()

const emit = defineEmits<{
  (e: 'change', key: string): void
}>()
</script>

<template>
  <view class="sticky top-0 z-10 bg-white">
    <view class="flex items-center px-3">
      <view
        v-for="tab in tabs"
        :key="tab.key"
        class="relative mr-6 py-2 text-15px"
        :class="active === tab.key ? 'font-bold text-primary' : 'text-#303133'"
        @click="emit('change', tab.key)"
      >
        {{ tab.label }}
        <view
          v-if="active === tab.key"
          class="absolute bottom-0 left-1/2 h-3px w-20px rounded-full bg-primary -translate-x-1/2"
        />
      </view>
    </view>
  </view>
</template>
