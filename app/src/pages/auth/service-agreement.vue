<script lang="ts" setup>
import { SERVICE_AGREEMENT_BODY, SERVICE_AGREEMENT_TITLE } from './service-agreement-content'

definePage({
  style: {
    navigationBarTitleText: '订货商城服务协议',
    navigationBarBackgroundColor: '#ffffff',
    navigationBarTextStyle: 'black',
  },
})
</script>

<template>
  <view class="min-h-screen bg-white px-16px py-16px">
    <view class="mb-16px text-18px text-#111827 font-semibold">
      {{ SERVICE_AGREEMENT_TITLE }}
    </view>
    <text class="block whitespace-pre-wrap text-14px text-#374151 leading-24px">{{ SERVICE_AGREEMENT_BODY }}</text>
  </view>
</template>
