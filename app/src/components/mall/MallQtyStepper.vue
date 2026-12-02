<script lang="ts" setup>
import { formatCartQty, nextQuantity, quantityStep } from '@/utils/mallCart'

const props = withDefaults(defineProps<{
  modelValue: number
  step?: number
  min?: number
  max?: number
  disabled?: boolean
  size?: 'sm' | 'md'
}>(), {
  step: 1,
  min: 0,
  max: 0,
  disabled: false,
  size: 'md',
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: number): void
  (e: 'change', value: number): void
}>()

const draft = ref(formatCartQty(props.modelValue))

watch(() => props.modelValue, (value) => {
  draft.value = formatCartQty(value)
})

const canMinus = computed(() => !props.disabled && Number(props.modelValue) > props.min)
const canPlus = computed(() => {
  if (props.disabled) {
    return false
  }
  if (props.max > 0 && Number(props.modelValue) >= props.max) {
    return false
  }
  return true
})

const boxClass = computed(() => props.size === 'sm' ? 'h-22px w-22px text-14px' : 'h-26px w-26px text-16px')
const inputClass = computed(() => props.size === 'sm' ? 'h-22px w-36px text-12px' : 'h-26px w-44px text-13px')

function commit(value: number) {
  const next = Number.isFinite(value) ? Math.max(props.min, value) : props.min
  const limited = props.max > 0 ? Math.min(next, props.max) : next
  draft.value = formatCartQty(limited)
  if (limited !== props.modelValue) {
    emit('update:modelValue', limited)
    emit('change', limited)
  }
}

function handleMinus() {
  if (!canMinus.value) {
    return
  }
  commit(nextQuantity(props.modelValue, -1, quantityStep({ minOrderQty: props.step }), props.max))
}

function handlePlus() {
  if (!canPlus.value) {
    return
  }
  commit(nextQuantity(props.modelValue, 1, quantityStep({ minOrderQty: props.step }), props.max))
}

function handleInput(event: any) {
  draft.value = String(event?.detail?.value ?? '')
}

function handleBlur() {
  const parsed = Number(draft.value)
  if (!draft.value || !Number.isFinite(parsed) || parsed <= 0) {
    commit(0)
    return
  }
  commit(parsed)
}
</script>

<template>
  <view class="inline-flex items-center" @click.stop>
    <view
      class="flex items-center justify-center rounded-4px border border-solid"
      :class="[boxClass, canMinus ? 'border-#dcdfe6 text-#303133' : 'border-#ebeef5 text-#c0c4cc']"
      @click="handleMinus"
    >
      <view class="i-carbon-subtract" />
    </view>
    <input
      class="mx-4px box-border border border-#dcdfe6 border-solid rounded-4px bg-white text-center text-#303133"
      :class="inputClass"
      type="digit"
      :disabled="disabled"
      :value="draft"
      @input="handleInput"
      @blur="handleBlur"
    >
    <view
      class="flex items-center justify-center rounded-4px border border-solid"
      :class="[boxClass, canPlus ? 'border-#dcdfe6 text-#303133' : 'border-#ebeef5 text-#c0c4cc']"
      @click="handlePlus"
    >
      <view class="i-carbon-add" />
    </view>
  </view>
</template>
