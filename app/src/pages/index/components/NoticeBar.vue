<script lang="ts" setup>
const emit = defineEmits<{
  (e: 'follow'): void
}>()

function handleFollow() {
  emit('follow')
}
</script>

<template>
  <view class="mx-3 mt-2 flex items-center rounded-8px bg-#ecf5ff px-3 py-2">
    <view class="i-carbon-notification mr-2 shrink-0 text-16px text-primary" />
    <text class="flex-1 truncate text-12px text-#303133">
      关注公众号，及时接收订单发货通知
    </text>
    <view
      class="ml-2 shrink-0 rounded-full bg-primary px-3 py-1 text-12px text-white active:opacity-80"
      @click="handleFollow"
    >
      去关注
    </view>
  </view>
</template>
