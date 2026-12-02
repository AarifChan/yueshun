import type { MallFontSize } from '@/api/types/mall-me'
import { computed, ref } from 'vue'

const STORAGE_KEY = 'mall-product-font-size'

export const mallFontSize = ref<MallFontSize>('normal')

/** 商品卡片各文案字号（随设置统一缩放，所有展示商品的页面共用） */
export const mallProductFont = computed(() => {
  const large = mallFontSize.value === 'large'
  return {
    name: large ? 'min-h-44px text-16px leading-22px' : 'min-h-36px text-13px leading-18px',
    spec: large ? 'text-12px' : 'text-11px',
    priceSymbol: large ? 'text-12px' : 'text-11px',
    price: large ? 'text-20px' : 'text-17px',
    unit: large ? 'text-11px' : 'text-10px',
    meta: large ? 'text-11px' : 'text-10px',
  }
})

export function readMallFontSize(): MallFontSize {
  try {
    const value = uni.getStorageSync(STORAGE_KEY)
    return value === 'large' ? 'large' : 'normal'
  }
  catch {
    return 'normal'
  }
}

export function applyMallFontSize(value: MallFontSize) {
  const next = value === 'large' ? 'large' : 'normal'
  mallFontSize.value = next
  uni.setStorageSync(STORAGE_KEY, next)
}

mallFontSize.value = readMallFontSize()
