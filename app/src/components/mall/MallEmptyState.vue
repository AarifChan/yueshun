<script lang="ts" setup>
withDefaults(defineProps<{
  text?: string
  buttonText?: string
}>(), {
  text: '暂无数据',
  buttonText: '去逛逛',
})

const emit = defineEmits<{
  (e: 'action'): void
}>()

function handleAction() {
  emit('action')
}
</script>

<template>
  <view class="flex flex-col items-center px-8 py-28">
    <view class="relative h-180px w-220px">
      <!-- 远山与云 -->
      <view class="absolute left-18px top-10px h-18px w-28px rounded-full bg-#e8eef6 opacity-80" />
      <view class="absolute right-24px top-6px h-16px w-36px rounded-full bg-#e8eef6 opacity-70" />
      <view class="absolute bottom-36px left-0 right-0 h-90px rounded-t-[110px] bg-#edf2f7" />
      <!-- 树 -->
      <view class="absolute bottom-78px left-22px">
        <view class="h-28px w-28px rounded-full bg-#d5dee8" />
        <view class="mx-auto mt--2px h-16px w-4px bg-#c5ced8" />
      </view>
      <view class="absolute bottom-88px left-46px">
        <view class="h-36px w-36px rounded-full bg-#d9e2ec" />
        <view class="mx-auto mt--2px h-20px w-5px bg-#c5ced8" />
      </view>
      <view class="absolute bottom-86px right-42px">
        <view class="h-32px w-32px rounded-full bg-#d9e2ec" />
        <view class="mx-auto mt--2px h-18px w-5px bg-#c5ced8" />
      </view>
      <view class="absolute bottom-74px right-18px">
        <view class="h-24px w-24px rounded-full bg-#d5dee8" />
        <view class="mx-auto mt--2px h-14px w-4px bg-#c5ced8" />
      </view>
      <!-- 打开的礼盒 -->
      <view class="absolute bottom-54px left-1/2 h-44px w-64px" style="transform: translateX(-50%)">
        <view class="absolute left-8px top--18px h-16px w-48px rounded-2px bg-#dfe6ee" style="transform: rotate(-18deg)" />
        <view class="h-44px w-64px overflow-hidden rounded-b-6px rounded-t-2px bg-#f7f9fb shadow-[0_6px_16px_rgba(15,23,42,0.06)]">
          <view class="mx-auto h-full w-8px bg-#eceff3" />
        </view>
        <view class="absolute left-1/2 top--6px h-10px w-10px rounded-full bg-#c5d0dc" style="transform: translateX(-50%)" />
      </view>
      <!-- 心形 -->
      <view class="absolute left-1/2 top-46px text-#c5d0dc" style="transform: translateX(-50%)">
        <view class="i-carbon-favorite-filled text-22px" />
      </view>
    </view>
    <view class="mt-8px text-14px text-#9AA3AF">
      {{ text }}
    </view>
    <view
      class="mt-28px h-44px w-180px flex items-center justify-center rounded-full bg-primary text-16px text-white"
      @click="handleAction"
    >
      {{ buttonText }}
    </view>
  </view>
</template>
