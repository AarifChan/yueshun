<script lang="ts" setup>
import { PRIVACY_POLICY_BODY, PRIVACY_POLICY_TITLE } from './privacy-policy-content'

definePage({
  style: {
    navigationBarTitleText: '订货商城隐私政策',
    navigationBarBackgroundColor: '#ffffff',
    navigationBarTextStyle: 'black',
  },
})
</script>

<template>
  <view class="min-h-screen bg-white px-16px py-16px">
    <view class="mb-16px text-18px text-#111827 font-semibold">
      {{ PRIVACY_POLICY_TITLE }}
    </view>
    <text class="block whitespace-pre-wrap text-14px text-#374151 leading-24px">{{ PRIVACY_POLICY_BODY }}</text>
  </view>
</template>
