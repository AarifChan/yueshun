import type { ICategoryTreeNode, IMallProduct, IMallProductQuery, IPageData } from './types/mall'
import { http } from '@/http/http'

/**
 * 商品分类树（含商品数量）
 * GET /products/categories/tree
 */
export function getCategoryTree() {
  return http.get<ICategoryTreeNode[]>('/products/categories/tree', { mall: 1 })
}

/**
 * 商城商品分页列表
 * GET /products
 */
export function getMallProductPage(query: IMallProductQuery) {
  return http.get<IPageData<IMallProduct>>('/products', {
    status: 1, // 只取上架商品
    mall: 1, // 排除「不显示到小程序商城」分类下的商品
    ...query,
  })
}
