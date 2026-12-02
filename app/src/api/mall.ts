import type { ICategoryTreeNode, ICreateMallOrderPayload, IMallBrand, IMallCartItem, IMallOrder, IMallProduct, IMallProductDetail, IMallProductQuery, IPageData } from './types/mall'
import { http } from '@/http/http'

/**
 * 商城分类树（未登录可访问）
 * GET /mall/categories/tree
 * 旧进程尚未注册该公开接口时，已登录回退到 GET /products/categories/tree?mall=1
 */
export async function getCategoryTree() {
  try {
    return await http.get<ICategoryTreeNode[]>('/mall/categories/tree')
  }
  catch (error) {
    const { useTokenStore } = await import('@/store/token')
    if (useTokenStore().updateNowTime().hasLogin) {
      return http.get<ICategoryTreeNode[]>('/products/categories/tree', { mall: 1 })
    }
    throw error
  }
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

/**
 * 品牌分页列表
 * GET /products/brands
 */
export function getMallBrands() {
  return http.get<IPageData<IMallBrand>>('/products/brands', { page: 1, pageSize: 500 })
}

/**
 * 商城购物车列表
 * GET /mall-carts
 */
export function getMallCarts(customerId: number) {
  return http.get<IMallCartItem[]>('/mall-carts', { customerId })
}

/**
 * 加入商城购物车
 * POST /mall-carts
 */
export function addMallCart(data: { customerId: number, productId: number, quantity: number, price: number }) {
  return http.post<IMallCartItem>('/mall-carts', data)
}

/**
 * 更新商城购物车数量
 * PUT /mall-carts/:id
 */
export function updateMallCart(id: number, data: { customerId: number, productId: number, quantity: number, price: number }) {
  return http.put<IMallCartItem>(`/mall-carts/${id}`, data)
}

/**
 * 删除商城购物车行
 * DELETE /mall-carts/:id
 */
export function deleteMallCart(id: number) {
  return http.delete(`/mall-carts/${id}`)
}

/**
 * 商品详情（购物车补齐名称/图片/库存）
 * GET /products/:id
 */
export function getMallProductDetail(id: number) {
  return http.get<IMallProductDetail>(`/products/${id}`)
}

/**
 * 创建商城订单
 * POST /mall-orders
 */
export function createMallOrder(data: ICreateMallOrderPayload) {
  return http.post<IMallOrder>('/mall-orders', data)
}

/**
 * 商城订单详情（含明细，用于快速下单「买过」）
 * GET /mall-orders/:id
 */
export function getMallOrder(id: number) {
  return http.get<IMallOrder & { items?: Array<{ productId: number, quantity: number, price: number, product?: IMallProduct }> }>(`/mall-orders/${id}`)
}

