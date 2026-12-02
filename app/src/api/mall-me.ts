import type {
  IMallAddress,
  IMallCoupon,
  IMallFavorite,
  IMallInvoice,
  IMallMeOrder,
  IMallMeProfile,
  IMallPointExchange,
  IMallStatement,
  MallFontSize,
  MallOrderTab,
} from './types/mall-me'
import type { IPageData } from './types/mall'
import { http } from '@/http/http'

export function getMallMe() {
  return http.get<IMallMeProfile>('/mall/me')
}

export function getMallMeOrders(query: { tab?: MallOrderTab | string, page?: number, pageSize?: number }) {
  return http.get<IPageData<IMallMeOrder>>('/mall/orders', query)
}

export function getMallStatement() {
  return http.get<IMallStatement>('/mall/statement')
}

export function getMallDownloads() {
  return http.get<IPageData<unknown>>('/mall/downloads')
}

export function getMallCoupons(scope: 'available' | 'mine' = 'available') {
  return http.get<IMallCoupon[]>('/mall/coupons', { scope })
}

export function claimMallCoupon(id: number) {
  return http.post(`/mall/coupons/${id}/claim`)
}

export function getMallPointExchanges() {
  return http.get<{ points: number, list: IMallPointExchange[] }>('/mall/point-exchanges')
}

export function getMallAddresses() {
  return http.get<IMallAddress[]>('/mall/addresses')
}

export function createMallAddress(data: Partial<IMallAddress>) {
  return http.post<IMallAddress>('/mall/addresses', data)
}

export function updateMallAddress(id: number, data: Partial<IMallAddress>) {
  return http.put<IMallAddress>(`/mall/addresses/${id}`, data)
}

export function deleteMallAddress(id: number) {
  return http.delete(`/mall/addresses/${id}`)
}

export function getMallInvoices() {
  return http.get<IMallInvoice[]>('/mall/invoices')
}

export function createMallInvoice(data: Partial<IMallInvoice>) {
  return http.post<IMallInvoice>('/mall/invoices', data)
}

export function updateMallInvoice(id: number, data: Partial<IMallInvoice>) {
  return http.put<IMallInvoice>(`/mall/invoices/${id}`, data)
}

export function deleteMallInvoice(id: number) {
  return http.delete(`/mall/invoices/${id}`)
}

export function getMallFavorites() {
  return http.get<IMallFavorite[]>('/mall/favorites')
}

export function addMallFavorite(productId: number) {
  return http.post('/mall/favorites', { productId })
}

export function deleteMallFavorite(id: number) {
  return http.delete(`/mall/favorites/${id}`)
}

export function formatMoney(value?: number | string | null) {
  const n = Number(value)
  return (Number.isFinite(n) ? n : 0).toFixed(2)
}

export function updateMallMeSettings(data: { fontSize: MallFontSize }) {
  return http.put<{ fontSize: MallFontSize }>('/mall/me/settings', data)
}
