<script lang="ts" setup>
const props = withDefaults(defineProps<{
  placeholder?: string
  keyword?: string
  /** false：点击跳转；true：本页输入搜索 */
  editable?: boolean
  showLayoutToggle?: boolean
  layout?: 'grid' | 'list'
}>(), {
  placeholder: '请输入商品名称/编号/条码',
  keyword: '',
  editable: false,
  showLayoutToggle: false,
  layout: 'grid',
})

const emit = defineEmits<{
  (e: 'update:keyword', value: string): void
  (e: 'search', keyword: string): void
  (e: 'filter'): void
  (e: 'toggle-layout'): void
  (e: 'click'): void
}>()

function handleBarClick() {
  if (!props.editable) {
    emit('click')
  }
}

function handleConfirm() {
  emit('search', props.keyword || '')
}

function handleClear() {
  emit('update:keyword', '')
  emit('search', '')
}
</script>

<template>
  <view class="flex items-center bg-white px-3 py-2">
    <view
      class="mr-2 h-32px w-32px flex shrink-0 items-center justify-center"
      @click="emit('filter')"
    >
      <view class="i-carbon-list text-22px text-#606266" />
    </view>
    <view
      class="h-32px flex flex-1 items-center rounded-full bg-#f2f3f5 px-3"
      @click="handleBarClick"
    >
      <view class="i-carbon-search mr-2 shrink-0 text-14px text-#909399" />
      <input
        v-if="editable"
        class="flex-1 text-13px"
        type="text"
        :value="keyword"
        :placeholder="placeholder"
        confirm-type="search"
        @input="emit('update:keyword', ($event.detail as any).value ?? '')"
        @confirm="handleConfirm"
      >
      <text v-else class="text-13px text-#909399">
        {{ placeholder }}
      </text>
      <view
        v-if="editable && keyword"
        class="i-carbon-close-filled ml-2 shrink-0 text-16px text-#c0c4cc"
        @click.stop="handleClear"
      />
    </view>
    <view
      v-if="showLayoutToggle"
      class="ml-2 h-32px w-32px flex shrink-0 items-center justify-center"
      @click="emit('toggle-layout')"
    >
      <view v-if="layout === 'grid'" class="i-carbon-grid text-22px text-#606266" />
      <view v-else class="i-carbon-list text-22px text-#606266" />
    </view>
  </view>
</template>
