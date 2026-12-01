<script lang="ts" setup>
defineOptions({
  name: 'CartPage',
})
definePage({
  style: {
    navigationBarTitleText: '购物车',
  },
})
</script>

<template>
  <view class="min-h-screen bg-#f5f6f8 px-4 pt-8">
    <view class="flex flex-col items-center justify-center py-30">
      <view class="i-carbon-shopping-cart mb-4 text-60px text-#c0c4cc" />
      <view class="text-15px text-#606266">
        购物车
      </view>
      <view class="mt-2 text-12px text-#909399">
        功能开发中，敬请期待
      </view>
    </view>
  </view>
</template>
