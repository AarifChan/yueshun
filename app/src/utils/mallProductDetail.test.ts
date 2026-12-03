import { describe, expect, it } from 'vitest'
import type { IMallProductDetail } from '@/api/types/mall'
import {
  detailDisplayPrice,
  formatDetailPrice,
  formatSeckillCountdown,
  isActiveSeckill,
  parseMallProductDetail,
  unitChipLabel,
  unitSheetLabel,
  formatRemainStock,
  visibleSpecs,
} from './mallProductDetail'

function detail(partial: Partial<IMallProductDetail> & { product: IMallProductDetail['product'] }): IMallProductDetail {
  return {
    units: [],
    totalStock: 0,
    specItems: [],
    ...partial,
  }
}

describe('formatSeckillCountdown', () => {
  it('按 天 HH:mm:ss 格式化，已结束返回空', () => {
    const now = new Date('2026-01-01T00:00:00+08:00').getTime()
    const end = new Date('2026-01-30T02:35:42+08:00')
    expect(formatSeckillCountdown(end, now)).toBe('29天 02:35:42')
    expect(formatSeckillCountdown(new Date(now - 1000), now)).toBe('')
    expect(formatSeckillCountdown('invalid', now)).toBe('')
  })
})

describe('isActiveSeckill', () => {
  it('只有进行中的特价才算有效', () => {
    const now = new Date('2026-01-10T00:00:00+08:00').getTime()
    expect(isActiveSeckill(null, now)).toBe(false)
    expect(isActiveSeckill({
      id: 1,
      name: '特价',
      startAt: '2026-01-01T00:00:00+08:00',
      endAt: '2026-01-20T00:00:00+08:00',
    }, now)).toBe(true)
    expect(isActiveSeckill({
      id: 1,
      name: '特价',
      startAt: '2026-01-01T00:00:00+08:00',
      endAt: '2026-01-05T00:00:00+08:00',
    }, now)).toBe(false)
  })
})

describe('formatDetailPrice / detailDisplayPrice', () => {
  it('整数价格不加小数，基本单位用商品采购价，辅助单位用单位参考采购价', () => {
    expect(formatDetailPrice(0)).toBe('0')
    expect(formatDetailPrice(11.5)).toBe('11.50')
    const product = {
      id: 1, categoryId: 0, brandId: 0, name: 'a', mallName: '', code: '', barcode: '',
      specification: '', unit: '支', image: '', purchasePrice: 8.8, retailPrice: 0, wholesalePrice: 0, minOrderQty: 0,
      status: 1, topicCategory: '', mallSortWeight: 0, categoryName: '', brandName: '',
      totalStock: 0, specCount: 0, defaultPrice: 0, salesQty: 0, tags: [],
    }
    expect(detailDisplayPrice(product, { id: 1, productId: 1, name: '支', conversion: 1, isDefault: true, allowSale: 1, defaultSale: 1, refPrice: 11.5, retailPrice: 20 })).toBe(8.8)
    expect(detailDisplayPrice(product, { id: 2, productId: 1, name: '盒', conversion: 10, isDefault: false, allowSale: 1, defaultSale: 0, refPrice: 80, retailPrice: 100 })).toBe(80)
  })
})

describe('parseMallProductDetail', () => {
  it('解析接口字段，无规格行时用商品规格展示一行，空仓库名留给页面回退', () => {
    const parsed = parseMallProductDetail(detail({
      product: {
        id: 2230, categoryId: 1, brandId: 0, name: '电缆剥线钳', mallName: '电缆剥线钳',
        code: 'SP2407000645', barcode: '', specification: '8寸电缆剥线钳', unit: '支',
        image: '/uploads/a.png', purchasePrice: 8.8, retailPrice: 0, wholesalePrice: 0, minOrderQty: 0, status: 1,
        topicCategory: '', mallSortWeight: 0, categoryName: '', brandName: '', totalStock: 0,
        specCount: 1, defaultPrice: 0, salesQty: 0, tags: [],
      },
      units: [{ id: 1, productId: 2230, name: '支', conversion: 1, isDefault: true, allowSale: 1, defaultSale: 1, refPrice: 8.8, retailPrice: 11.5, status: 1 }],
      totalStock: 17,
      specItems: [{ id: 5103, productId: 2230, specValue: '8寸电缆剥线钳', code: 'SP2407000645', onShelf: 1, stock: 17, price: 11.5, unit: '支' }],
      salesQty: 0,
      mainImages: ['/uploads/a.png'],
      specImages: [],
      warehouseName: '',
      warehouses: [{ id: 1, name: '主仓', stock: 17 }],
      seckill: null,
    }))
    expect(parsed?.product.name).toBe('电缆剥线钳')
    expect(parsed?.specs).toHaveLength(1)
    expect(parsed?.specs[0].specValue).toBe('8寸电缆剥线钳')
    expect(parsed?.specs[0].price).toBe(8.8)
    expect(parsed?.warehouseName).toBe('主仓')
    expect(parsed?.seckill).toBeNull()
    expect(parsed?.specImages).toEqual([])
  })

  it('后端未补新字段时，也能用 product/units/specItems/totalStock 渲染', () => {
    const parsed = parseMallProductDetail({
      product: {
        id: 2230, categoryId: 1, brandId: 0, name: '电缆剥线钳', mallName: '电缆剥线钳',
        code: 'SP2407000645', barcode: '', specification: '8寸电缆剥线钳', unit: '支',
        image: '/uploads/a.png', purchasePrice: 11.5, retailPrice: 0, wholesalePrice: 0, minOrderQty: 0, status: 1,
        topicCategory: '', mallSortWeight: 0, categoryName: '', brandName: '', totalStock: 17,
        specCount: 1, defaultPrice: 0, salesQty: 0, tags: [],
      },
      units: [{ id: 1, productId: 2230, name: '支', conversion: 1, isDefault: true, allowSale: 1, defaultSale: 1, refPrice: 11.5, retailPrice: 20, status: 1 }],
      totalStock: 17,
      specItems: [{ id: 5103, productId: 2230, specValue: '8寸电缆剥线钳', code: 'SP2407000645', onShelf: 1 }],
    })
    expect(parsed?.specs).toHaveLength(1)
    expect(parsed?.specs[0].specValue).toBe('8寸电缆剥线钳')
    expect(parsed?.specs[0].stock).toBe(17)
    expect(parsed?.mainImages).toEqual(['/uploads/a.png'])
    expect(parsed?.seckill).toBeNull()
    expect(parsed?.warehouseName).toBe('')
    expect(detailDisplayPrice(parsed!.product, parsed!.units[0], parsed!.specs[0])).toBe(11.5)
  })

  it('仅看有货会过滤无库存规格，不编造额外规格', () => {
    const specs = visibleSpecs([
      { id: 1, productId: 1, specValue: '有货', code: 'A', onShelf: 1, stock: 2 },
      { id: 2, productId: 1, specValue: '无货', code: 'B', onShelf: 1, stock: 0 },
    ], true)
    expect(specs.map(item => item.specValue)).toEqual(['有货'])
  })
})

describe('unit labels', () => {
  it('芯片用 盒(12个)，选择单位弹层用 箱(1箱=100卷)，不编造单位', () => {
    expect(unitChipLabel({ name: '个', conversion: 1 }, '个')).toBe('个')
    expect(unitChipLabel({ name: '盒', conversion: 12 }, '个')).toBe('盒(12个)')
    expect(unitSheetLabel({ name: '卷', conversion: 1 }, '卷')).toBe('卷')
    expect(unitSheetLabel({ name: '箱', conversion: 100 }, '卷')).toBe('箱(1箱=100卷)')
    expect(unitChipLabel(null)).toBe('')
  })
})

describe('formatRemainStock', () => {
  it('对齐截图「剩余30支」格式', () => {
    expect(formatRemainStock(30, '支')).toBe('剩余30支')
    expect(formatRemainStock(17, '支')).toBe('剩余17支')
    expect(formatRemainStock(0, '')).toBe('剩余0')
  })
})

describe('detailDisplayPrice 对电缆剥线钳', () => {
  it('订货价为 0 时仍显示参考采购价 8.25，不用零售价 11.5', () => {
    const product = {
      id: 2230, categoryId: 0, brandId: 0, name: '电缆剥线钳', mallName: '电缆剥线钳',
      code: 'SP2407000645', barcode: '', specification: '8寸电缆剥线钳', unit: '支',
      image: '', purchasePrice: 8.25, retailPrice: 11.5, wholesalePrice: 0, minOrderQty: 0,
      status: 1, topicCategory: '', mallSortWeight: 0, categoryName: '', brandName: '',
      totalStock: 17, specCount: 1, defaultPrice: 0, salesQty: 0, tags: [],
    }
    const unit = { id: 1, productId: 2230, name: '支', conversion: 1, isDefault: true, allowSale: 1, defaultSale: 1, refPrice: 8.25, retailPrice: 11.5 }
    expect(detailDisplayPrice(product, unit, { id: 1, productId: 2230, specValue: '8寸电缆剥线钳', code: '', onShelf: 1, price: 0 })).toBe(8.25)
    expect(formatDetailPrice(8.25)).toBe('8.25')
  })
})
