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
  /** 参考采购价，对应 products.purchase_price / 指掌商品列表「参考采购价」 */
  purchasePrice: number
  retailPrice: number
  wholesalePrice: number
  minOrderQty: number
  /** 1 表示不控制可售库存 */
  noAvailableStockControl?: number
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
  brandId?: number
  topicCategory?: string
  stockStatus?: 'in' | 'out'
  orderBy?: 'createdAt' | 'salesQty' | 'mallSortWeight' | 'name' | 'code'
  order?: 'asc' | 'desc'
}

/** 品牌列表项（GET /products/brands） */
export interface IMallBrand {
  id: number
  name: string
  code: string
  status: number
}

/** 商城购物车项（GET/POST /mall-carts） */
export interface IMallCartItem {
  id: number
  customerId: number
  productId: number
  quantity: number
  price: number
}

export interface ICreateMallOrderItem {
  productId: number
  quantity: number
  price: number
  remark?: string
}

export interface ICreateMallOrderPayload {
  customerId: number
  remark?: string
  items: ICreateMallOrderItem[]
}

export interface IMallOrder {
  id: number
  customerId: number
  orderNo: string
  amount: number
  totalAmount: number
  status: string
  remark?: string
}


/** 商品辅助单位（GET /products/:id 的 units） */
export interface IMallProductUnit {
  id: number
  productId: number
  name: string
  conversion: number
  isDefault: boolean
  barcode?: string
  allowSale: number
  defaultSale: number
  defaultPurchase?: number
  storageType?: number
  refPrice?: number
  wholesalePrice?: number
  retailPrice?: number
  minSalePrice?: number
  defaultPrice?: number
  status?: number
}

/** 商品规格行（GET /products/:id 的 specItems / specs） */
export interface IMallProductSpec {
  id: number
  productId: number
  specValue: string
  code: string
  barcode?: string
  onShelf: number
  sort?: number
  /** 该规格价格；无独立规格价时与商品价相同 */
  price?: number
  /** 剩余库存；当前为商品总库存，各规格共用 */
  stock?: number
  unit?: string
  image?: string
}

export interface IMallWarehouseStock {
  id: number
  name: string
  stock: number
}

/** 仅在该商品明确参与且进行中的限时特价时出现 */
export interface IMallSeckill {
  id: number
  name: string
  startAt: string
  endAt: string
}

/** GET /products/:id 详情（含商城补充字段） */
export interface IMallProductDetail {
  product: IMallProduct & {
    warehouseId?: number
    description?: string
    videoUrl?: string
    detailContent?: string
    minSalePrice?: number
    maxOrderQty?: number
    noAvailableStockControl?: number
  }
  units: IMallProductUnit[]
  barcodes?: unknown[]
  totalStock: number
  specItems: IMallProductSpec[]
  specs?: IMallProductSpec[]
  tagIds?: number[]
  categoryName?: string
  brandName?: string
  warehouseName?: string
  warehouses?: IMallWarehouseStock[]
  salesQty?: number
  defaultPrice?: number
  mainImages?: string[]
  specImages?: string[]
  seckill?: IMallSeckill | null
}
