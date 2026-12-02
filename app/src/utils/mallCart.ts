import type { IMallCartItem, IMallProduct } from '@/api/types/mall'

/** 购物车接口没有的规格/单位/仓库/备注，仅前端本地保存 */
export interface IMallCartExtras {
  specId?: number
  specValue?: string
  unitId?: number
  unitName?: string
  warehouseId?: number
  warehouseName?: string
  remark?: string
}

/** 购物车行（前端用商品详情补齐后的结构） */
export interface IMallCartLine extends IMallCartItem, IMallCartExtras {
  product?: IMallProduct | null
}

export const MALL_CART_EXTRAS_KEY = 'mall-cart-line-extras'

export function loadCartExtras(): Record<string, IMallCartExtras> {
  try {
    const raw = uni.getStorageSync(MALL_CART_EXTRAS_KEY)
    if (raw && typeof raw === 'object') {
      return raw as Record<string, IMallCartExtras>
    }
  }
  catch {}
  return {}
}

export function saveCartExtras(map: Record<string, IMallCartExtras>) {
  try {
    uni.setStorageSync(MALL_CART_EXTRAS_KEY, map)
  }
  catch {}
}

export function mergeCartExtras(line: IMallCartItem, extras?: Record<string, IMallCartExtras>): IMallCartLine {
  const extra = extras?.[String(line.id)] || {}
  return { ...line, ...extra }
}

/** 订货价：优先默认订货价，否则零售价；都没有则是 0，不编造价格 */
export function productPrice(product?: Pick<IMallProduct, 'defaultPrice' | 'retailPrice'> | null): number {
  if (!product) {
    return 0
  }
  if (Number(product.defaultPrice) > 0) {
    return Number(product.defaultPrice)
  }
  if (Number(product.retailPrice) > 0) {
    return Number(product.retailPrice)
  }
  return Number(product.defaultPrice) || Number(product.retailPrice) || 0
}

/** 步进/起订量，未设置时按 1 */
export function quantityStep(product?: Pick<IMallProduct, 'minOrderQty'> | null): number {
  const n = Number(product?.minOrderQty)
  return n > 0 ? n : 1
}

/** 按步进加减，减到 0 表示从购物车移除 */
export function nextQuantity(current: number, delta: 1 | -1, step = 1, max = 0): number {
  const size = step > 0 ? step : 1
  const base = Number(current) > 0 ? Number(current) : 0
  if (delta < 0) {
    const next = base - size
    return next > 0 ? next : 0
  }
  const start = base > 0 ? base : 0
  const next = start + size
  if (max > 0 && next > max) {
    return max
  }
  return next
}

export function cartLineAmount(item: Pick<IMallCartItem, 'quantity' | 'price'>): number {
  return (Number(item.quantity) || 0) * (Number(item.price) || 0)
}

export function cartTotals(items: Array<Pick<IMallCartItem, 'id' | 'quantity' | 'price'>>, selectedIds: number[]) {
  const selected = new Set(selectedIds)
  const lines = items.filter(item => selected.has(item.id))
  return {
    skuCount: lines.length,
    quantity: lines.reduce((sum, item) => sum + (Number(item.quantity) || 0), 0),
    amount: lines.reduce((sum, item) => sum + cartLineAmount(item), 0),
  }
}

export function formatCartQty(value: number): string {
  if (!Number.isFinite(value)) {
    return '0'
  }
  const rounded = Math.round(value * 10000) / 10000
  return String(rounded)
}

export function formatCartMoney(value?: number | string | null): string {
  const n = Number(value)
  return (Number.isFinite(n) ? n : 0).toFixed(2)
}

export function findCartLine(
  items: IMallCartLine[] | undefined,
  productId: number,
  extras?: Pick<IMallCartExtras, 'specId' | 'unitId'>,
): IMallCartLine | undefined {
  const list = items || []
  if (extras && (extras.specId || extras.unitId)) {
    const matched = list.find((item) => {
      if (item.productId !== productId) {
        return false
      }
      if (extras.specId && Number(item.specId || 0) !== Number(extras.specId)) {
        return false
      }
      if (extras.unitId && Number(item.unitId || 0) !== Number(extras.unitId)) {
        return false
      }
      return true
    })
    if (matched) {
      return matched
    }
  }
  return list.find(item => item.productId === productId)
}

export function cartQuantityOf(items: IMallCartItem[] | undefined, productId: number): number {
  return (items || [])
    .filter(item => item.productId === productId)
    .reduce((sum, item) => sum + (Number(item.quantity) || 0), 0)
}

/** 把 GET /products/:id 的响应整理成列表同款结构 */
export function mapProductDetail(data: any): IMallProduct | null {
  const p = data?.product ?? data
  if (!p || !p.id) {
    return null
  }
  return {
    id: Number(p.id) || 0,
    categoryId: Number(p.categoryId) || 0,
    brandId: Number(p.brandId) || 0,
    name: p.name || '',
    mallName: p.mallName || '',
    code: p.code || '',
    barcode: p.barcode || '',
    specification: p.specification || '',
    unit: p.unit || '',
    image: p.image || '',
    retailPrice: Number(p.retailPrice) || 0,
    wholesalePrice: Number(p.wholesalePrice) || 0,
    minOrderQty: Number(p.minOrderQty) || 0,
    status: Number(p.status) || 0,
    topicCategory: p.topicCategory || '',
    mallSortWeight: Number(p.mallSortWeight) || 0,
    categoryName: p.categoryName || '',
    brandName: p.brandName || '',
    totalStock: Number(data?.totalStock ?? p.totalStock) || 0,
    specCount: Number(p.specCount) || (Array.isArray(data?.specItems) ? data.specItems.length : 0),
    defaultPrice: Number(p.defaultPrice) || 0,
    salesQty: Number(p.salesQty) || 0,
    tags: Array.isArray(p.tags) ? p.tags : [],
  }
}
