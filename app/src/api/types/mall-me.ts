export interface IMallOrderCounts {
  pendingPay: number
  pendingAudit: number
  pendingShip: number
  pendingReceive: number
  returns: number
}

export interface IMallMeVisibility {
  showPayable: boolean
  showCredit: boolean
  showPrepay: boolean
  showPoints: boolean
  showCoupons: boolean
  orderPendingPay: boolean
  orderPendingAudit: boolean
  orderPendingDelivery: boolean
  orderPendingReceive: boolean
  orderReturns: boolean
  svcPointMall: boolean
  svcCouponCenter: boolean
  svcStatement: boolean
  svcFavorites: boolean
  svcInvoice: boolean
  svcAddress: boolean
  svcDownload: boolean
}

export type MallFontSize = 'normal' | 'large'

export interface IMallMeProfile {
  fontSize?: MallFontSize
  name: string
  phone: string
  avatar?: string
  companyName: string
  accountName: string
  customerId: number
  payable: number
  creditLimit: number
  prepaid: number
  points: number
  couponCount: number
  orderCounts: IMallOrderCounts
  visibility: IMallMeVisibility
}

export type MallOrderTab = 'all' | 'pendingPay' | 'pendingAudit' | 'pendingShip' | 'pendingReceive' | 'returns'

export interface IMallMeOrder {
  id: number
  source: 'mall_order' | 'sales_order' | 'sales_return' | string
  billNo: string
  billDate: string
  amount: number
  status: string
  statusText: string
  tab: MallOrderTab | string
}

export interface IMallStatementItem {
  id: number
  source: string
  billNo: string
  billDate: string
  amount: number
  status: string
  type: string
}

export interface IMallStatement {
  customerId: number
  accountName: string
  payable: number
  prepaid: number
  creditLimit: number
  items: IMallStatementItem[]
}

export interface IMallCoupon {
  id: number
  couponId?: number
  name: string
  faceValue: number
  minAmount: number
  status?: string
  claimed?: boolean
  receivedAt?: string
  validStart?: string | null
  validEnd?: string | null
}

export interface IMallPointExchange {
  id: number
  productId: number
  product: string
  code: string
  image: string
  points: number
  enabled: boolean
}

export interface IMallAddress {
  id: number
  name: string
  phone: string
  region: string
  address: string
  isDefault: number
}

export interface IMallInvoice {
  id: number
  titleType: string
  title: string
  taxNo: string
  bankName: string
  bankAccount: string
  address: string
  phone: string
  isDefault: number
}

export interface IMallFavorite {
  id: number
  productId: number
  name: string
  code: string
  image: string
  specification: string
  purchasePrice: number
  retailPrice: number
}
