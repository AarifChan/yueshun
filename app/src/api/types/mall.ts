/**
 * 商城（小程序端）相关类型定义
 * 对应后端 zhizhang-server 的 /products 与 /mall-* 接口
 */

/** 后端统一分页结构 data 字段 */
export interface IPageData<T> {
  list: T[]
  total: number
  page: number
  pageSize: number
}

/** 商品分类（基础字段，对应 model.ProductCategory） */
export interface IProductCategory {
  id: number
  parentId: number
  name: string
  code: string
  image: string
  sort: number
  status: number
}

/** 分类树节点（GET /products/categories/tree） */
export interface ICategoryTreeNode extends IProductCategory {
  productCount: number
  hasChildren: boolean
  children: ICategoryTreeNode[]
}

/** 商城商品列表项（GET /products 返回的 ProductResp） */
export interface IMallProduct {
  id: number
  categoryId: number
  brandId: number
  name: string
  /** 商城展示名称，为空时展示 name */
  mallName: string
  code: string
  barcode: string
  specification: string
  unit: string
  image: string
  retailPrice: number
  wholesalePrice: number
  minOrderQty: number
  status: number
  topicCategory: string
  mallSortWeight: number
  categoryName: string
  brandName: string
  totalStock: number
  specCount: number
  /** 默认价格级别的订货价，0 表示未设置 */
  defaultPrice: number
  /** 销量（已完成销售出库累计） */
  salesQty: number
  tags: string[]
}

/** 商品列表查询参数 */
export interface IMallProductQuery {
  page: number
  pageSize: number
  keyword?: string
  categoryId?: number
  topicCategory?: string
  orderBy?: 'createdAt' | 'salesQty' | 'mallSortWeight' | 'name' | 'code'
  order?: 'asc' | 'desc'
}
