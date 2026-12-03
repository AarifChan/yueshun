<script lang="ts" setup>
import type { IMallProductUnit } from '@/api/types/mall'
import type { IMallCartLine } from '@/utils/mallCart'
import { getMallProductDetail } from '@/api/mall'
import MallEmptyState from '@/components/mall/MallEmptyState.vue'
import MallQtyStepper from '@/components/mall/MallQtyStepper.vue'
import MallUnitSheet from '@/components/mall/MallUnitSheet.vue'
import { useMallCart } from '@/hooks/useMallCart'
import { resolveFileUrl } from '@/utils'
import { cartTotals, formatCartQty, quantityStep } from '@/utils/mallCart'
import { defaultSaleUnit, parseMallProductDetail, unitStock } from '@/utils/mallProductDetail'

defineOptions({
  name: 'CartPage',
})
definePage({
  style: {
    navigationBarTitleText: '购物车',
    enablePullDownRefresh: true,
  },
})

const { items, loading, refresh, setQuantity, removeMany, checkout, patchExtras } = useMallCart()

const selectedIds = ref<number[]>([])
const submitting = ref(false)
const unitSheetVisible = ref(false)
const unitTargetId = ref(0)
const unitOptions = ref<IMallProductUnit[]>([])
const unitBaseName = ref('')
const unitCurrentId = ref(0)
const unitCache = new Map<number, { units: IMallProductUnit[], warehouses: Array<{ id: number, name: string, stock: number }>, warehouseName: string, totalStock: number, baseName: string }>()

const validItems = computed(() => items.value.filter(item => item.product && item.product.status !== 0))
const allIds = computed(() => validItems.value.map(item => item.id))
const allSelected = computed(() => allIds.value.length > 0 && allIds.value.every(id => selectedIds.value.includes(id)))
const totals = computed(() => cartTotals(items.value, selectedIds.value))

watch(() => items.value.map(item => item.id).join(','), (next, prev) => {
  const valid = new Set(allIds.value)
  selectedIds.value = selectedIds.value.filter(id => valid.has(id))
  if ((!prev || prev === '') && allIds.value.length) {
    selectedIds.value = [...allIds.value]
  }
})

function displayName(item: IMallCartLine) {
  return item.product?.mallName || item.product?.name || '商品已失效'
}

function imageOf(item: IMallCartLine) {
  return resolveFileUrl(item.product?.image)
}

function specLabel(item: IMallCartLine) {
  return item.specValue || item.product?.specification || ''
}

function unitName(item: IMallCartLine) {
  return item.unitName || item.product?.unit || ''
}

function warehouseName(item: IMallCartLine) {
  return item.warehouseName || '主仓库'
}

function remainText(item: IMallCartLine) {
  const stock = Number(item.product?.totalStock) || 0
  const unit = unitName(item)
  return `剩余${formatCartQty(stock)}${unit}`
}

function isSelected(id: number) {
  return selectedIds.value.includes(id)
}

function toggleItem(id: number) {
  if (selectedIds.value.includes(id)) {
    selectedIds.value = selectedIds.value.filter(item => item !== id)
  }
  else {
    selectedIds.value = [...selectedIds.value, id]
  }
}

function toggleAll() {
  selectedIds.value = allSelected.value ? [] : [...allIds.value]
}

async function handleQtyChange(item: IMallCartLine, quantity: number) {
  if (!item.product) {
    return
  }
  await setQuantity(item.product, quantity, {
    silent: true,
    price: item.price,
    extras: {
      specId: item.specId,
      specValue: item.specValue,
      unitId: item.unitId,
      unitName: item.unitName,
      warehouseId: item.warehouseId,
      warehouseName: item.warehouseName,
      remark: item.remark,
    },
  })
}

function handleRemark(item: IMallCartLine, event: any) {
  const value = String(event?.detail?.value ?? '')
  patchExtras(item.id, { remark: value })
}

async function ensureDetail(productId: number) {
  if (unitCache.has(productId)) {
    return unitCache.get(productId)!
  }
  const data = await getMallProductDetail(productId)
  const parsed = parseMallProductDetail(data)
  const units = parsed?.units?.length
    ? parsed.units
    : (parsed?.product?.unit
        ? [{
            id: 0,
            productId,
            name: parsed.product.unit,
            conversion: 1,
            isDefault: true,
            allowSale: 1,
            defaultSale: 1,
          }]
        : [])
  const info = {
    units,
    warehouses: parsed?.warehouses || [],
    warehouseName: parsed?.warehouseName || '',
    totalStock: parsed?.totalStock || 0,
    baseName: parsed?.product.unit || '',
  }
  unitCache.set(productId, info)
  return info
}

async function openUnitSheet(item: IMallCartLine) {
  if (!item.productId) {
    return
  }
  try {
    const info = await ensureDetail(item.productId)
    unitOptions.value = info.units
    unitBaseName.value = info.baseName
    unitCurrentId.value = item.unitId || defaultSaleUnit(info.units, info.baseName)?.id || 0
    unitTargetId.value = item.id
    unitSheetVisible.value = true
  }
  catch {
    uni.showToast({ title: '单位信息加载失败', icon: 'none' })
  }
}

async function handleSelectUnit(unit: IMallProductUnit) {
  const item = items.value.find(row => row.id === unitTargetId.value)
  if (!item?.product) {
    return
  }
  const info = unitCache.get(item.productId)
  const stock = unitStock(info?.totalStock || item.product.totalStock || 0, unit)
  const conversion = Number(unit.conversion) || 1
  const basePrice = item.price / (Number((info?.units || []).find(u => u.id === item.unitId)?.conversion) || 1)
  const purchase = Number(item.product.purchasePrice) || 0
  const nextPrice = (conversion === 1 && purchase > 0 ? purchase : 0)
    || (Number(unit.refPrice) > 0 && unit.refPrice)
    || (purchase > 0 && conversion > 0 ? purchase * conversion : 0)
    || (basePrice * conversion)
  await setQuantity(item.product, item.quantity, {
    silent: true,
    price: Number(nextPrice) || item.price,
    extras: {
      specId: item.specId,
      specValue: item.specValue,
      unitId: unit.id,
      unitName: unit.name,
      warehouseId: item.warehouseId,
      warehouseName: item.warehouseName,
      remark: item.remark,
    },
  })
  // stock display uses product.totalStock; keep real data, don't overwrite with converted guess in product
  void stock
}

async function handleWarehouse(item: IMallCartLine) {
  try {
    const info = await ensureDetail(item.productId)
    const list = info.warehouses
    if (!list.length) {
      return
    }
    uni.showActionSheet({
      itemList: list.map(row => `${row.name}（库存${formatCartQty(row.stock)}）`),
      success: (res) => {
        const picked = list[res.tapIndex]
        if (picked) {
          patchExtras(item.id, { warehouseId: picked.id, warehouseName: picked.name })
        }
      },
    })
  }
  catch {
    uni.showToast({ title: '仓库信息加载失败', icon: 'none' })
  }
}

async function handleDeleteSelected() {
  if (!selectedIds.value.length) {
    uni.showToast({ title: '请选择要删除的商品', icon: 'none' })
    return
  }
  const ok = await new Promise<boolean>((resolve) => {
    uni.showModal({
      title: '提示',
      content: '确定删除已选商品吗？',
      success: res => resolve(Boolean(res.confirm)),
      fail: () => resolve(false),
    })
  })
  if (ok) {
    await removeMany(selectedIds.value)
    selectedIds.value = []
  }
}

function goShop() {
  uni.switchTab({ url: '/pages/index/index' })
}

async function submitOrder() {
  if (!selectedIds.value.length) {
    uni.showToast({ title: '请选择要下单的商品', icon: 'none' })
    return
  }
  if (submitting.value) {
    return
  }
  const ok = await new Promise<boolean>((resolve) => {
    uni.showModal({
      title: '确认下单',
      content: `共 ${totals.value.skuCount} 种 ${formatCartQty(totals.value.quantity)} 件，是否提交？`,
      success: res => resolve(Boolean(res.confirm)),
      fail: () => resolve(false),
    })
  })
  if (!ok) {
    return
  }
  submitting.value = true
  try {
    const order = await checkout(selectedIds.value)
    if (order) {
      selectedIds.value = []
      uni.showModal({
        title: '下单成功',
        content: order.orderNo ? `订单号 ${order.orderNo}` : '订单已提交',
        confirmText: '查看订单',
        cancelText: '继续购物',
        success: (res) => {
          if (res.confirm) {
            uni.navigateTo({ url: '/pages/me/orders' })
          }
        },
      })
    }
  }
  finally {
    submitting.value = false
  }
}

onShow(() => {
  refresh()
})

onPullDownRefresh(async () => {
  await refresh()
  uni.stopPullDownRefresh()
})
</script>

<template>
  <view class="box-border min-h-screen bg-#f5f6f8 pb-120px">
    <view v-if="loading && !items.length" class="py-40px text-center text-13px text-#909399">
      加载中...
    </view>

    <MallEmptyState v-else-if="!items.length" text="购物车是空的~" @action="goShop" />

    <view v-else class="px-12px pt-12px">
      <view
        v-for="item in validItems"
        :key="item.id"
        class="mb-12px rounded-12px bg-white px-12px py-12px"
      >
        <view class="flex items-start">
          <view class="mt-24px mr-10px" @click="toggleItem(item.id)">
            <view
              class="h-20px w-20px flex items-center justify-center rounded-full border border-solid"
              :class="isSelected(item.id) ? 'border-primary bg-primary' : 'border-#c0c4cc bg-white'"
            >
              <view v-if="isSelected(item.id)" class="i-carbon-checkmark text-12px text-white" />
            </view>
          </view>
          <image
            v-if="imageOf(item)"
            :src="imageOf(item)"
            class="h-72px w-72px shrink-0 rounded-6px bg-#f7f8fa"
            mode="aspectFill"
          />
          <view v-else class="h-72px w-72px flex shrink-0 items-center justify-center rounded-6px bg-#f7f8fa">
            <view class="i-carbon-image text-22px text-#dcdfe6" />
          </view>
          <view class="ml-10px min-w-0 flex-1">
            <view class="text-15px text-#303133 font-medium">
              {{ displayName(item) }}
            </view>
            <view v-if="specLabel(item)" class="mt-4px text-13px text-#909399">
              {{ specLabel(item) }}
            </view>
            <view class="mt-4px text-12px text-#909399">
              编号：{{ item.product?.code }}
            </view>
            <view class="mt-4px text-12px text-#909399">
              {{ remainText(item) }}
            </view>
          </view>
        </view>

        <view class="mt-12px flex items-center justify-between">
          <view class="flex items-center text-13px text-#f43f3f" @click="openUnitSheet(item)">
            <text>时价/{{ unitName(item) }}</text>
            <view class="i-carbon-chevron-down ml-2px text-12px" />
          </view>
          <MallQtyStepper
            :model-value="item.quantity"
            :step="quantityStep(item.product)"
            size="sm"
            @change="(value: number) => handleQtyChange(item, value)"
          />
        </view>

        <view class="mt-12px flex items-center justify-between" @click="handleWarehouse(item)">
          <text class="text-14px text-#303133 font-medium">
            发货仓库
          </text>
          <view class="flex items-center text-14px text-#303133">
            <text>{{ warehouseName(item) }}</text>
            <view class="i-carbon-chevron-right ml-2px text-14px text-#c0c4cc" />
          </view>
        </view>

        <view class="mt-8px flex items-center">
          <text class="mr-8px text-14px text-#303133">
            备注
          </text>
          <input
            class="flex-1 py-6px text-14px text-#303133"
            :value="item.remark || ''"
            placeholder="请输入"
            placeholder-class="text-#c0c4cc"
            @input="(event: any) => handleRemark(item, event)"
          >
        </view>
      </view>
    </view>

    <view
      v-if="items.length"
      class="fixed bottom-50px left-0 right-0 z-20 flex items-center bg-white px-12px py-8px"
    >
      <view class="mr-8px flex items-center" @click="toggleAll">
        <view
          class="h-20px w-20px flex items-center justify-center rounded-full border border-solid"
          :class="allSelected ? 'border-primary bg-primary' : 'border-#c0c4cc bg-white'"
        >
          <view v-if="allSelected" class="i-carbon-checkmark text-12px text-white" />
        </view>
      </view>
      <view class="min-w-0 flex-1">
        <view class="text-14px text-#f43f3f">
          合计时价
        </view>
        <view class="text-11px text-#909399">
          种类{{ totals.skuCount }}数量<span class="text-primary">{{ formatCartQty(totals.quantity) }}</span>
        </view>
      </view>
      <view class="mx-12px h-36px w-36px flex items-center justify-center" @click="handleDeleteSelected">
        <view class="i-carbon-trash-can text-22px text-#606266" />
      </view>
      <view
        class="h-40px w-96px flex items-center justify-center rounded-full bg-primary text-16px text-white"
        :class="submitting ? 'opacity-60' : ''"
        @click="submitOrder"
      >
        下单
      </view>
    </view>

    <MallUnitSheet
      v-model:visible="unitSheetVisible"
      :units="unitOptions"
      :current-id="unitCurrentId"
      :base-name="unitBaseName"
      @select="handleSelectUnit"
    />
  </view>
</template>
