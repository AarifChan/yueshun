import { describe, expect, it } from 'vitest'
import type { IMallCartItem, IMallProduct } from '@/api/types/mall'
import {
  cartLineAmount,
  cartQuantityOf,
  cartTotals,
  findCartLine,
  formatCartMoney,
  formatCartQty,
  mapProductDetail,
  nextQuantity,
  productPrice,
  quantityStep,
} from './mallCart'

function product(partial: Partial<IMallProduct> & { id: number }): IMallProduct {
  return {
    categoryId: 0,
    brandId: 0,
    name: '商品',
    mallName: '',
    code: '',
    barcode: '',
    specification: '',
    unit: '个',
    image: '',
    purchasePrice: 0,
    retailPrice: 0,
    wholesalePrice: 0,
    minOrderQty: 0,
    status: 1,
    topicCategory: '',
    mallSortWeight: 0,
    categoryName: '',
    brandName: '',
    totalStock: 0,
    specCount: 0,
    defaultPrice: 0,
    salesQty: 0,
    tags: [],
    ...partial,
  }
}

describe('productPrice', () => {
  it('用参考采购价，不用默认订货价或零售价，没有采购价则是 0', () => {
    expect(productPrice(product({ id: 1, purchasePrice: 31, defaultPrice: 12.5, retailPrice: 20 }))).toBe(31)
    expect(productPrice(product({ id: 1, purchasePrice: 0, defaultPrice: 12.5, retailPrice: 20 }))).toBe(0)
    expect(productPrice(product({ id: 1, purchasePrice: 0, defaultPrice: 0, retailPrice: 0 }))).toBe(0)
    expect(productPrice(undefined)).toBe(0)
  })
})

describe('quantityStep / nextQuantity', () => {
  it('未设置起订量时步进为 1', () => {
    expect(quantityStep(product({ id: 1 }))).toBe(1)
    expect(quantityStep(product({ id: 1, minOrderQty: 5 }))).toBe(5)
  })

  it('从 0 加到起订量，减到 0 表示移除', () => {
    expect(nextQuantity(0, 1, 5)).toBe(5)
    expect(nextQuantity(5, 1, 5)).toBe(10)
    expect(nextQuantity(5, -1, 5)).toBe(0)
    expect(nextQuantity(2, -1, 5)).toBe(0)
  })
})

describe('cart totals', () => {
  const items: IMallCartItem[] = [
    { id: 1, customerId: 9, productId: 11, quantity: 2, price: 10 },
    { id: 2, customerId: 9, productId: 12, quantity: 3, price: 1.5 },
  ]

  it('只合计勾选行，金额按接口里的单价 * 数量', () => {
    expect(cartLineAmount(items[0])).toBe(20)
    expect(cartTotals(items, [1, 2])).toEqual({ skuCount: 2, quantity: 5, amount: 24.5 })
    expect(cartTotals(items, [2])).toEqual({ skuCount: 1, quantity: 3, amount: 4.5 })
    expect(cartTotals(items, [])).toEqual({ skuCount: 0, quantity: 0, amount: 0 })
  })

  it('按商品汇总数量，并找到对应购物车行', () => {
    expect(cartQuantityOf(items, 11)).toBe(2)
    expect(findCartLine(items, 12)?.id).toBe(2)
    expect(formatCartQty(2.5)).toBe('2.5')
    expect(formatCartMoney(4.5)).toBe('4.50')
  })
})

describe('mapProductDetail', () => {
  it('读取 GET /products/:id 的 product + totalStock，缺字段不编造价格', () => {
    const mapped = mapProductDetail({
      totalStock: 8,
      product: { id: 5511, name: '多功能钢丝钳', mallName: '', purchasePrice: 0, retailPrice: 0, defaultPrice: 0, unit: '个' },
    })
    expect(mapped?.id).toBe(5511)
    expect(mapped?.name).toBe('多功能钢丝钳')
    expect(mapped?.totalStock).toBe(8)
    expect(mapped?.defaultPrice).toBe(0)
    expect(mapProductDetail({})).toBeNull()
  })
})
