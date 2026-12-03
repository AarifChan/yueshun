import type {
  IMallProduct,
  IMallProductDetail,
  IMallProductSpec,
  IMallProductUnit,
  IMallSeckill,
  IMallWarehouseStock,
} from '@/api/types/mall'
import { mapProductDetail, productPrice } from '@/utils/mallCart'

export interface IParsedMallProductDetail {
  product: IMallProduct
  units: IMallProductUnit[]
  specs: IMallProductSpec[]
  warehouses: IMallWarehouseStock[]
  warehouseName: string
  salesQty: number
  mainImages: string[]
  specImages: string[]
  seckill: IMallSeckill | null
  totalStock: number
}

function asNumber(value: unknown, fallback = 0): number {
  const n = Number(value)
  return Number.isFinite(n) ? n : fallback
}

function asString(value: unknown): string {
  return typeof value === 'string' ? value : value == null ? '' : String(value)
}

function saleUnits(units: IMallProductUnit[] | undefined): IMallProductUnit[] {
  return (units || []).filter((unit) => {
    if (unit.status === 0) {
      return false
    }
    // allowSale 缺省或为 1 时允许销售；显式 0 不展示
    return Number(unit.allowSale) !== 0
  })
}

/** 展示指掌商品列表的参考采购价：基本单位用 products.purchasePrice；辅助单位用 unit.refPrice，没有则按换算系数折算。不用订货价/零售价，也不用规格上可能残留的旧价。 */
export function detailDisplayPrice(
  product: IMallProduct | null | undefined,
  unit?: IMallProductUnit | null,
  _spec?: IMallProductSpec | null,
): number {
  const purchase = asNumber(product?.purchasePrice)
  const conversion = unit ? asNumber(unit.conversion, 1) : 1
  // 基本单位（换算为 1）与商品列表「参考采购价」对齐，不改用可能不同的单位 refPrice
  if (purchase > 0 && conversion === 1) {
    return purchase
  }
  if (unit) {
    const ref = asNumber(unit.refPrice)
    if (ref > 0) {
      return ref
    }
  }
  if (purchase > 0 && conversion > 0) {
    return purchase * conversion
  }
  return productPrice(product)
}

/** 列表同款：整数不加小数 */
export function formatDetailPrice(value: number): string {
  const n = Number(value)
  if (!Number.isFinite(n)) {
    return '0'
  }
  return Number.isInteger(n) ? String(n) : n.toFixed(2)
}

export function formatSoldQty(value: number): string {
  const n = Number(value)
  if (!Number.isFinite(n)) {
    return '0'
  }
  const rounded = Math.round(n * 10000) / 10000
  return String(rounded)
}

/**
 * 距结束倒计时，格式与截图一致：29天 02:35:42
 * 已结束返回空字符串，由页面隐藏横条。
 */
export function formatSeckillCountdown(endAt: string | Date, now = Date.now()): string {
  const end = endAt instanceof Date ? endAt.getTime() : new Date(endAt).getTime()
  if (!Number.isFinite(end)) {
    return ''
  }
  const diff = end - now
  if (diff <= 0) {
    return ''
  }
  const totalSeconds = Math.floor(diff / 1000)
  const days = Math.floor(totalSeconds / 86400)
  const hours = Math.floor((totalSeconds % 86400) / 3600)
  const minutes = Math.floor((totalSeconds % 3600) / 60)
  const seconds = totalSeconds % 60
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${days}天 ${pad(hours)}:${pad(minutes)}:${pad(seconds)}`
}

export function isActiveSeckill(seckill: IMallSeckill | null | undefined, now = Date.now()): seckill is IMallSeckill {
  if (!seckill?.endAt) {
    return false
  }
  const start = seckill.startAt ? new Date(seckill.startAt).getTime() : 0
  const end = new Date(seckill.endAt).getTime()
  if (!Number.isFinite(end)) {
    return false
  }
  if (Number.isFinite(start) && start > now) {
    return false
  }
  return end > now
}

export function defaultSaleUnit(units: IMallProductUnit[], productUnit?: string): IMallProductUnit | null {
  const list = saleUnits(units)
  if (!list.length) {
    return null
  }
  return list.find(item => item.defaultSale === 1)
    || list.find(item => item.isDefault)
    || list.find(item => item.name === productUnit)
    || list[0] || null
}

export function unitStock(totalStock: number, unit?: IMallProductUnit | null): number {
  const stock = asNumber(totalStock)
  const conversion = asNumber(unit?.conversion, 1) || 1
  if (conversion === 1) {
    return stock
  }
  const value = stock / conversion
  return Math.round(value * 10000) / 10000
}


/** 规格行剩余库存文案，对齐截图「剩余30支」 */
export function formatRemainStock(stock: number, unit?: string): string {
  const qty = formatSoldQty(stock)
  const name = (unit || '').trim()
  return name ? `剩余${qty}${name}` : `剩余${qty}`
}
export function visibleSpecs(specs: IMallProductSpec[], inStockOnly: boolean): IMallProductSpec[] {
  if (!inStockOnly) {
    return specs
  }
  return specs.filter(item => asNumber(item.stock) > 0 && Number(item.onShelf) !== 0)
}

export function parseMallProductDetail(data: IMallProductDetail | null | undefined): IParsedMallProductDetail | null {
  if (!data) {
    return null
  }
  const product = mapProductDetail(data)
  if (!product) {
    return null
  }
  const defaultPrice = asNumber(data.defaultPrice ?? (data.product as IMallProduct | undefined)?.defaultPrice)
  product.defaultPrice = defaultPrice || product.defaultPrice
  product.salesQty = asNumber(data.salesQty ?? product.salesQty)
  product.totalStock = asNumber(data.totalStock ?? product.totalStock)
  product.categoryName = data.categoryName || product.categoryName
  product.brandName = data.brandName || product.brandName
  product.unit = product.unit || asString((data.product as IMallProduct | undefined)?.unit)
  product.noAvailableStockControl = asNumber((data.product as IMallProduct | undefined)?.noAvailableStockControl)

  const units = saleUnits(data.units)
  const rawSpecs = (data.specs && data.specs.length ? data.specs : data.specItems) || []
  const price = detailDisplayPrice(product, defaultSaleUnit(units, product.unit))
  const specs: IMallProductSpec[] = rawSpecs
    .filter(item => Number((item as IMallProductSpec).onShelf) !== 0 || (item as IMallProductSpec).id)
    .filter(item => Number((item as IMallProductSpec).onShelf) !== 0)
    .map((item) => {
      const spec = item as IMallProductSpec
      return {
        id: asNumber(spec.id),
        productId: asNumber(spec.productId) || product.id,
        specValue: asString(spec.specValue),
        code: asString(spec.code),
        barcode: asString(spec.barcode),
        onShelf: asNumber(spec.onShelf, 1),
        sort: asNumber(spec.sort),
        // 展示价一律用参考采购价，忽略接口 specs.price（旧进程可能仍是订货价 0 或零售价）
        price,
        stock: asNumber(spec.stock ?? product.totalStock),
        unit: asString(spec.unit) || product.unit,
        image: asString(spec.image),
      }
    })

  // 没有规格行时，用商品自身的规格/名称展示一行，不另编 SKU
  if (!specs.length) {
    specs.push({
      id: 0,
      productId: product.id,
      specValue: product.specification || product.mallName || product.name,
      code: product.code,
      barcode: product.barcode,
      onShelf: 1,
      sort: 0,
      price,
      stock: product.totalStock,
      unit: product.unit,
      image: product.image,
    })
  }

  const warehouses = Array.isArray(data.warehouses) ? data.warehouses : []
  const warehouseName = asString(data.warehouseName) || warehouses[0]?.name || ''
  const mainImages = (data.mainImages || []).filter(Boolean)
  if (!mainImages.length && product.image) {
    mainImages.push(product.image)
  }

  return {
    product,
    units,
    specs,
    warehouses,
    warehouseName,
    salesQty: product.salesQty,
    mainImages,
    specImages: (data.specImages || []).filter(Boolean),
    seckill: data.seckill || null,
    totalStock: product.totalStock,
  }
}

/** 规格弹层里的单位按钮：个、盒(12个) */
export function unitChipLabel(unit: { name?: string, conversion?: number } | null | undefined, baseName = ''): string {
  const name = (unit?.name || '').trim()
  if (!name) {
    return ''
  }
  const conversion = Number(unit?.conversion) || 1
  const base = (baseName || '').trim()
  if (conversion > 1 && base && name !== base) {
    const qty = Number.isInteger(conversion) ? String(conversion) : String(conversion)
    return `${name}(${qty}${base})`
  }
  return name
}

/** 购物车「选择单位」：卷、箱(1箱=100卷) */
export function unitSheetLabel(unit: { name?: string, conversion?: number } | null | undefined, baseName = ''): string {
  const name = (unit?.name || '').trim()
  if (!name) {
    return ''
  }
  const conversion = Number(unit?.conversion) || 1
  const base = (baseName || '').trim()
  if (conversion > 1 && base) {
    const qty = Number.isInteger(conversion) ? String(conversion) : String(conversion)
    return `${name}(1${name}=${qty}${base})`
  }
  return name
}

