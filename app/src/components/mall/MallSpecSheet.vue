<script lang="ts" setup>
import type { IMallProduct, IMallProductSpec, IMallProductUnit } from '@/api/types/mall'
import { getMallProductDetail } from '@/api/mall'
import MallQtyStepper from '@/components/mall/MallQtyStepper.vue'
import { useMallCart } from '@/hooks/useMallCart'
import { resolveFileUrl } from '@/utils'
import { findCartLine, formatCartQty } from '@/utils/mallCart'
import {
  defaultSaleUnit,
  detailDisplayPrice,
  formatDetailPrice,
  isActiveSeckill,
  parseMallProductDetail,
  unitChipLabel,
  unitStock,
  visibleSpecs,
  type IParsedMallProductDetail,
} from '@/utils/mallProductDetail'

const props = defineProps<{
  visible: boolean
  productId?: number
}>()

const emit = defineEmits<{
  (e: 'update:visible', value: boolean): void
}>()

const cart = useMallCart()
const loading = ref(false)
const detail = ref<IParsedMallProductDetail | null>(null)
const selectedUnitId = ref(0)
const selectedSpecId = ref(0)
const selectedWarehouseId = ref(0)
const inStockOnly = ref(false)
const qtyMap = ref<Record<number, number>>({})

const product = computed(() => detail.value?.product)
const displayName = computed(() => product.value?.mallName || product.value?.name || '')
const seckillOn = computed(() => isActiveSeckill(detail.value?.seckill || null))

const unitOptions = computed<IMallProductUnit[]>(() => {
  const units = detail.value?.units || []
  if (units.length) {
    return units
  }
  const name = product.value?.unit
  if (!name) {
    return []
  }
  return [{
    id: 0,
    productId: product.value?.id || 0,
    name,
    conversion: 1,
    isDefault: true,
    allowSale: 1,
    defaultSale: 1,
  }]
})
const selectedUnit = computed(() => unitOptions.value.find(item => item.id === selectedUnitId.value) || unitOptions.value[0] || null)
const baseUnitName = computed(() => product.value?.unit || selectedUnit.value?.name || '')
const currentStock = computed(() => {
  const warehouses = detail.value?.warehouses || []
  const current = warehouses.find(item => item.id === selectedWarehouseId.value)
  const base = current ? Number(current.stock) || 0 : Number(detail.value?.totalStock) || 0
  return unitStock(base, selectedUnit.value)
})
const displaySpecs = computed(() => {
  const specs = (detail.value?.specs || []).map(item => ({
    ...item,
    stock: currentStock.value,
    unit: selectedUnit.value?.name || item.unit || product.value?.unit || '',
    price: detailDisplayPrice(product.value, selectedUnit.value, item),
  }))
  return visibleSpecs(specs, inStockOnly.value)
})
const selectedSpec = computed(() => {
  return displaySpecs.value.find(item => item.id === selectedSpecId.value) || displaySpecs.value[0] || null
})
const warehouseLabel = computed(() => {
  const current = (detail.value?.warehouses || []).find(item => item.id === selectedWarehouseId.value)
  return current?.name || detail.value?.warehouseName || '主仓库'
})
const hasWarehouseOptions = computed(() => (detail.value?.warehouses || []).length > 1)

function thumbOf(spec: IMallProductSpec) {
  return resolveFileUrl(spec.image || product.value?.image)
}

function isOutOfStock(spec: IMallProductSpec) {
  if (product.value?.noAvailableStockControl) {
    return false
  }
  return !(Number(spec.stock) || 0)
}

async function loadDetail(id: number) {
  loading.value = true
  try {
    const data = await getMallProductDetail(id)
    const parsed = parseMallProductDetail(data)
    detail.value = parsed
    if (!parsed) {
      uni.showToast({ title: '商品不存在', icon: 'none' })
      return
    }
    const unit = defaultSaleUnit(parsed.units, parsed.product.unit)
    selectedUnitId.value = unit?.id || 0
    selectedSpecId.value = parsed.specs[0]?.id || 0
    const designated = Number((data.product as { warehouseId?: number } | undefined)?.warehouseId) || 0
    const warehouses = parsed.warehouses || []
    selectedWarehouseId.value = (designated && warehouses.find(item => item.id === designated)?.id)
      || warehouses[0]?.id
      || 0
    const nextQty: Record<number, number> = {}
    for (const spec of parsed.specs) {
      const line = findCartLine(cart.items.value, parsed.product.id, { specId: spec.id, unitId: selectedUnitId.value })
        || (spec.id === parsed.specs[0]?.id ? findCartLine(cart.items.value, parsed.product.id) : undefined)
      if (line && (!line.specId || Number(line.specId) === Number(spec.id))) {
        nextQty[spec.id] = Number(line.quantity) || 0
      }
    }
    qtyMap.value = nextQty
  }
  catch {
    uni.showToast({ title: '商品加载失败', icon: 'none' })
    detail.value = null
  }
  finally {
    loading.value = false
  }
}

watch(
  () => [props.visible, props.productId] as const,
  async ([visible, id]) => {
    if (visible && id) {
      await loadDetail(id)
    }
    if (!visible) {
      detail.value = null
      qtyMap.value = {}
    }
  },
)

function close() {
  emit('update:visible', false)
}

function selectSpec(spec: IMallProductSpec) {
  selectedSpecId.value = spec.id
}

function selectUnit(unit: IMallProductUnit) {
  selectedUnitId.value = unit.id
}

function toggleInStock() {
  inStockOnly.value = !inStockOnly.value
}

function handleWarehouse() {
  const list = detail.value?.warehouses || []
  if (list.length <= 1) {
    return
  }
  uni.showActionSheet({
    itemList: list.map(item => `${item.name}（库存${formatCartQty(item.stock)}）`),
    success: (res) => {
      const picked = list[res.tapIndex]
      if (picked) {
        selectedWarehouseId.value = picked.id
      }
    },
  })
}

function productForCart(spec: IMallProductSpec): IMallProduct | null {
  if (!product.value) {
    return null
  }
  const price = detailDisplayPrice(product.value, selectedUnit.value, spec)
  return {
    ...product.value,
    purchasePrice: price,
    defaultPrice: price,
    retailPrice: price,
  }
}

async function handleQtyChange(spec: IMallProductSpec, quantity: number) {
  const prev = Number(qtyMap.value[spec.id] || 0)
  qtyMap.value = { ...qtyMap.value, [spec.id]: quantity }
  const target = productForCart(spec)
  if (!target) {
    return
  }
  const warehouse = (detail.value?.warehouses || []).find(item => item.id === selectedWarehouseId.value)
  const ok = await cart.setQuantity(target, quantity, {
    silent: true,
    price: detailDisplayPrice(product.value, selectedUnit.value, spec),
    extras: {
      specId: spec.id,
      specValue: spec.specValue,
      unitId: selectedUnit.value?.id,
      unitName: selectedUnit.value?.name || spec.unit || product.value?.unit,
      warehouseId: selectedWarehouseId.value,
      warehouseName: warehouse?.name || detail.value?.warehouseName,
    },
  })
  if (!ok) {
    qtyMap.value = { ...qtyMap.value, [spec.id]: prev }
  }
  else {
    selectedSpecId.value = spec.id
  }
}
</script>

<template>
  <view v-if="visible" class="fixed inset-0 z-50 flex flex-col bg-black/40" @click="close">
    <view class="mt-auto max-h-80vh flex flex-col rounded-t-16px bg-white pb-50px" @click.stop>
      <view v-if="loading && !detail" class="py-40px text-center text-13px text-#909399">
        加载中...
      </view>
      <template v-else-if="detail">
        <view class="relative flex items-start px-12px pt-16px pb-12px">
          <scroll-view scroll-y class="mr-10px h-120px w-64px shrink-0">
            <view
              v-for="spec in (detail.specs || [])"
              :key="spec.id || spec.specValue"
              class="relative mb-8px"
              @click="selectSpec(spec)"
            >
              <image
                v-if="thumbOf(spec)"
                :src="thumbOf(spec)"
                class="h-56px w-56px rounded-4px bg-#f5f6f8"
                :class="selectedSpecId === spec.id ? 'ring-1 ring-primary' : ''"
                mode="aspectFill"
              />
              <view v-else class="h-56px w-56px flex items-center justify-center rounded-4px bg-#f5f6f8">
                <view class="i-carbon-image text-18px text-#dcdfe6" />
              </view>
              <view
                v-if="seckillOn"
                class="absolute left-0 top-0 rounded-br-4px rounded-tl-4px bg-#f43f3f px-4px py-1px text-9px text-white"
              >
                限时特价
              </view>
            </view>
          </scroll-view>
          <view class="min-w-0 flex-1 pr-24px">
            <view class="text-16px text-#303133 font-medium leading-22px">
              {{ displayName }}
            </view>
            <view class="mt-8px text-13px text-#909399">
              编号：{{ product?.code || '--' }}
            </view>
            <view class="mt-6px text-13px text-#909399">
              当前选中：{{ selectedSpec?.specValue || product?.specification || '--' }}
            </view>
          </view>
          <view class="absolute right-12px top-16px h-24px w-24px flex items-center justify-center" @click="close">
            <view class="i-carbon-close text-20px text-#909399" />
          </view>
        </view>

        <scroll-view scroll-y class="min-h-0 flex-1">
          <view class="flex items-center justify-between px-16px py-14px" @click="handleWarehouse">
            <text class="text-14px text-#303133 font-medium">
              发货仓库
            </text>
            <view class="flex items-center text-14px text-#303133">
              <text>{{ warehouseLabel }}</text>
              <view v-if="hasWarehouseOptions" class="i-carbon-chevron-right ml-2px text-14px text-#c0c4cc" />
            </view>
          </view>

          <view class="px-16px pt-4px">
            <view class="flex items-center justify-between">
              <text class="text-14px text-#303133 font-medium">
                单位
              </text>
              <view class="flex items-center" @click="toggleInStock">
                <view
                  class="mr-6px h-16px w-16px flex items-center justify-center rounded-2px border border-solid"
                  :class="inStockOnly ? 'border-primary bg-primary' : 'border-#dcdfe6 bg-white'"
                >
                  <view v-if="inStockOnly" class="i-carbon-checkmark text-12px text-white" />
                </view>
                <text class="text-13px text-#303133">
                  仅看有货
                </text>
              </view>
            </view>
            <view class="mt-10px flex flex-wrap">
              <view
                v-for="unit in unitOptions"
                :key="unit.id || unit.name"
                class="mb-8px mr-8px rounded-6px px-16px py-7px text-13px"
                :class="selectedUnitId === unit.id ? 'bg-primary text-white' : 'bg-#f2f3f5 text-#303133'"
                @click="selectUnit(unit)"
              >
                {{ unitChipLabel(unit, baseUnitName) }}
              </view>
            </view>
          </view>

          <view class="px-16px pt-8px pb-16px">
            <text class="text-14px text-#303133 font-medium">
              规格
            </text>
            <view v-if="!displaySpecs.length" class="py-20px text-center text-13px text-#909399">
              暂无有货规格
            </view>
            <view
              v-for="spec in displaySpecs"
              :key="spec.id || spec.specValue"
              class="border-#f2f3f5 border-b border-solid py-14px"
              @click="selectSpec(spec)"
            >
              <view class="text-15px text-#303133">
                {{ spec.specValue }}
              </view>
              <view class="mt-6px flex items-end justify-between">
                <view>
                  <view class="flex items-baseline">
                    <text class="text-15px text-#f43f3f">
                      ¥{{ formatDetailPrice(spec.price || 0) }}
                    </text>
                    <text v-if="spec.unit" class="text-13px text-#909399">
                      /{{ spec.unit }}
                    </text>
                  </view>
                  <view v-if="isOutOfStock(spec)" class="mt-4px text-12px text-#909399">
                    缺货
                  </view>
                  <view v-else class="mt-4px text-12px text-#909399">
                    剩余{{ formatCartQty(spec.stock || 0) }}{{ spec.unit || '' }}
                  </view>
                </view>
                <view v-if="isOutOfStock(spec)" class="text-13px text-#c0c4cc">
                  无库存
                </view>
                <MallQtyStepper
                  v-else
                  :model-value="qtyMap[spec.id] || 0"
                  size="sm"
                  @change="(value: number) => handleQtyChange(spec, value)"
                />
              </view>
            </view>
          </view>
        </scroll-view>
      </template>
    </view>
  </view>
</template>
