<script lang="ts" setup>
export interface IBanner {
  id: number | string
  /** 图片地址，为空时渲染文字占位 */
  image?: string
  tag?: string
  title: string
  subtitle?: string
  /** 渐变色背景（无图时使用） */
  bg?: string
}

withDefaults(defineProps<{
  banners?: IBanner[]
}>(), {
  banners: () => [],
})

const emit = defineEmits<{
  (e: 'click', banner: IBanner): void
}>()
</script>

<template>
  <view class="px-3 pt-2">
    <swiper
      class="h-150px overflow-hidden rounded-10px"
      autoplay
      circular
      :interval="4000"
      indicator-dots
      indicator-color="rgba(255,255,255,0.5)"
      indicator-active-color="#ffffff"
    >
      <swiper-item v-for="banner in banners" :key="banner.id" @click="emit('click', banner)">
        <image
          v-if="banner.image"
          :src="banner.image"
          class="h-full w-full"
          mode="aspectFill"
        />
        <view
          v-else
          class="relative h-full w-full flex flex-col justify-center px-6"
          :style="{ background: banner.bg || 'linear-gradient(135deg, #4a7ddb 0%, #0957DE 100%)' }"
        >
          <view v-if="banner.tag" class="mb-1 self-start rounded-4px bg-#ff9800 px-2 py-1 text-11px text-white font-bold">
            {{ banner.tag }}
          </view>
          <text class="text-24px text-white font-bold">
            {{ banner.title }}
          </text>
          <text v-if="banner.subtitle" class="mt-1 text-12px text-white opacity-85">
            {{ banner.subtitle }}
          </text>
        </view>
      </swiper-item>
    </swiper>
  </view>
</template>
