<script lang="ts" setup>
const props = withDefaults(defineProps<{
  placeholder?: string
}>(), {
  placeholder: '请输入商品名称/编号/条码',
})

const emit = defineEmits<{
  (e: 'search', keyword: string): void
  (e: 'scan', code: string): void
}>()

function handleClick() {
  // 跳转搜索页
  uni.navigateTo({ url: '/pages/search/search' })
}

function handleScan() {
  uni.scanCode({
    success: (res) => {
      if (res.result) {
        emit('scan', res.result)
      }
    },
    fail: () => {
      uni.showToast({ title: '扫码取消', icon: 'none' })
    },
  })
}
</script>

<template>
  <view class="flex items-center px-3 py-2">
    <view
      class="mr-2 h-32px w-32px flex shrink-0 items-center justify-center"
      @click="handleScan"
    >
      <view class="i-carbon-scan text-22px text-#606266" />
    </view>
    <view
      class="h-32px flex flex-1 items-center rounded-full bg-#f2f3f5 px-3"
      @click="handleClick"
    >
      <view class="i-carbon-search mr-2 text-14px text-#909399" />
      <text class="text-13px text-#909399">
        {{ props.placeholder }}
      </text>
    </view>
  </view>
</template>
