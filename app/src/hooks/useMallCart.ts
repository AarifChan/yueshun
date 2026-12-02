import { computed, ref } from 'vue'
import type { IMallCartItem, IMallProduct } from '@/api/types/mall'
import { addMallCart, createMallOrder, deleteMallCart, getMallCarts, getMallProductDetail, updateMallCart } from '@/api/mall'
import { getMallMe } from '@/api/mall-me'
import { useTokenStore } from '@/store/token'
import { tabbarList, tabbarStore } from '@/tabbar/store'
import {
  cartQuantityOf,
  findCartLine,
  loadCartExtras,
  mapProductDetail,
  mergeCartExtras,
  productPrice,
  quantityStep,
  saveCartExtras,
  type IMallCartExtras,
  type IMallCartLine,
} from '@/utils/mallCart'

const count = ref(0)
const customerId = ref(0)
let meResolved = false
const items = ref<IMallCartLine[]>([])
const loading = ref(false)
const mutating = ref(false)
const productCache = new Map<number, IMallProduct | null>()
const queues = new Map<number, Promise<unknown>>()

function syncCount() {
  count.value = items.value.reduce((sum, item) => sum + (Number(item.quantity) || 0), 0)
  const idx = tabbarList.value.findIndex(item => (item.pagePath || '').includes('pages/cart/cart'))
  if (idx >= 0) {
    if (count.value > 0) {
      tabbarStore.setTabbarItemBadge(idx, count.value)
    }
    else {
      const list = tabbarList.value
      if (list[idx]) {
        list[idx].badge = undefined as unknown as typeof list[number]['badge']
      }
    }
  }
}

function enqueue<T>(productId: number, task: () => Promise<T>): Promise<T> {
  const prev = queues.get(productId) || Promise.resolve()
  const next = prev.then(task, task)
  queues.set(productId, next.catch(() => undefined))
  return next
}

async function enrich(list: IMallCartItem[]): Promise<IMallCartLine[]> {
  const uniqueIds = Array.from(new Set(list.map(item => item.productId).filter(Boolean)))
  await Promise.all(uniqueIds.map(async (id) => {
    if (productCache.has(id)) {
      return
    }
    try {
      const detail = await getMallProductDetail(id)
      productCache.set(id, mapProductDetail(detail))
    }
    catch {
      productCache.set(id, null)
    }
  }))
  const extras = loadCartExtras()
  return list.map(item => ({
    ...mergeCartExtras(item, extras),
    product: productCache.get(item.productId) ?? null,
  }))
}

function cacheProduct(product?: IMallProduct | null) {
  if (product?.id) {
    productCache.set(product.id, product)
  }
}

/**
 * 商城购物车数量、加减与结算。依赖已有 /mall/me、/mall-carts、/products/:id、/mall-orders。
 * 当前账号未绑定客户时无法加购（例如本地 admin 账号），不会用假客户数据绕过。
 */
export function useMallCart() {
  const hasCustomer = computed(() => customerId.value > 0)

  async function resolveCustomerId(force = false) {
    if (!force && meResolved) {
      return customerId.value
    }
    try {
      const me = await getMallMe()
      customerId.value = me.customerId || 0
    }
    catch {
      customerId.value = 0
    }
    meResolved = true
    return customerId.value
  }

  async function refresh() {
    const tokenStore = useTokenStore()
    if (!tokenStore.updateNowTime().hasLogin) {
      meResolved = false
      customerId.value = 0
      items.value = []
      count.value = 0
      syncCount()
      return
    }
    const cid = await resolveCustomerId()
    if (!cid) {
      items.value = []
      count.value = 0
      syncCount()
      return
    }
    loading.value = true
    try {
      const list = await getMallCarts(cid)
      items.value = await enrich(list || [])
      syncCount()
    }
    catch {
      // 列表页仍可浏览商品，购物车角标失败时保持上次数量
    }
    finally {
      loading.value = false
    }
  }

  async function ensureCanMutate(): Promise<number | 0> {
    const tokenStore = useTokenStore()
    if (!tokenStore.updateNowTime().hasLogin) {
      uni.showToast({ title: '请先登录', icon: 'none' })
      return 0
    }
    const cid = await resolveCustomerId()
    if (!cid) {
      uni.showToast({ title: '当前账号未绑定客户，无法加入购物车', icon: 'none' })
      return 0
    }
    return cid
  }

  function persistExtras(lineId: number, extras?: IMallCartExtras) {
    if (!lineId || !extras) {
      return
    }
    const map = loadCartExtras()
    map[String(lineId)] = { ...(map[String(lineId)] || {}), ...extras }
    saveCartExtras(map)
  }

  function patchExtras(lineId: number, extras: IMallCartExtras) {
    persistExtras(lineId, extras)
    items.value = items.value.map(item => item.id === lineId ? { ...item, ...extras } : item)
  }

  async function setQuantity(product: IMallProduct, quantity: number, options?: { toast?: string, silent?: boolean, extras?: IMallCartExtras, price?: number }) {
    cacheProduct(product)
    const cid = await ensureCanMutate()
    if (!cid) {
      return false
    }
    const extraKey = options?.extras?.specId || options?.extras?.unitId || 0
    return enqueue(product.id * 100000 + Number(extraKey), async () => {
      mutating.value = true
      try {
        const existing = findCartLine(items.value, product.id, options?.extras)
        const nextQty = Number(quantity) || 0
        const price = options?.price ?? existing?.price ?? productPrice(product)
        const extras = options?.extras
        if (nextQty <= 0) {
          if (existing) {
            await deleteMallCart(existing.id)
            items.value = items.value.filter(item => item.id !== existing.id)
            syncCount()
          }
          return true
        }
        if (existing) {
          const updated = await updateMallCart(existing.id, {
            customerId: cid,
            productId: product.id,
            quantity: nextQty,
            price,
          })
          persistExtras(existing.id, extras)
          items.value = items.value.map(item => item.id === existing.id
            ? { ...item, ...updated, ...extras, product: item.product || product }
            : item)
          syncCount()
        }
        else {
          const created = await addMallCart({
            customerId: cid,
            productId: product.id,
            quantity: nextQty,
            price,
          })
          persistExtras(created.id, extras)
          items.value = [...items.value, { ...created, ...extras, product }]
          syncCount()
        }
        if (!options?.silent && options?.toast) {
          uni.showToast({ title: options.toast, icon: 'none' })
        }
        return true
      }
      catch {
        uni.showToast({ title: '更新购物车失败', icon: 'none' })
        return false
      }
      finally {
        mutating.value = false
      }
    })
  }

  async function add(product: IMallProduct) {
    const existing = findCartLine(items.value, product.id)
    const step = quantityStep(product)
    const next = (existing ? Number(existing.quantity) || 0 : 0) + step
    return setQuantity(product, next, { toast: '已加入购物车' })
  }

  async function remove(id: number) {
    const cid = await ensureCanMutate()
    if (!cid) {
      return false
    }
    try {
      await deleteMallCart(id)
      const map = loadCartExtras()
      delete map[String(id)]
      saveCartExtras(map)
      items.value = items.value.filter(item => item.id !== id)
      syncCount()
      return true
    }
    catch {
      uni.showToast({ title: '删除失败', icon: 'none' })
      return false
    }
  }

  async function removeMany(ids: number[]) {
    const unique = Array.from(new Set(ids.filter(Boolean)))
    const results = await Promise.all(unique.map(id => remove(id)))
    return results.every(Boolean)
  }

  function quantityOf(productId: number) {
    return cartQuantityOf(items.value, productId)
  }

  async function checkout(selectedIds: number[], remark = '') {
    const cid = await ensureCanMutate()
    if (!cid) {
      return null
    }
    const selected = items.value.filter(item => selectedIds.includes(item.id))
    if (!selected.length) {
      uni.showToast({ title: '请选择要结算的商品', icon: 'none' })
      return null
    }
    if (selected.some(item => !item.product || item.product.status === 0)) {
      uni.showToast({ title: '存在失效商品，请先取消勾选', icon: 'none' })
      return null
    }
    try {
      const order = await createMallOrder({
        customerId: cid,
        remark,
        items: selected.map(item => ({
          productId: item.productId,
          quantity: item.quantity,
          price: item.price,
          remark: item.remark || '',
        })),
      })
      await Promise.all(selected.map(item => deleteMallCart(item.id)))
      const map = loadCartExtras()
      selected.forEach((item) => {
        delete map[String(item.id)]
      })
      saveCartExtras(map)
      items.value = items.value.filter(item => !selectedIds.includes(item.id))
      syncCount()
      return order
    }
    catch {
      uni.showToast({ title: '下单失败', icon: 'none' })
      return null
    }
  }

  function goCart() {
    uni.switchTab({ url: '/pages/cart/cart' })
  }

  return {
    count,
    items,
    loading,
    mutating,
    customerId,
    hasCustomer,
    refresh,
    add,
    setQuantity,
    remove,
    removeMany,
    quantityOf,
    checkout,
    patchExtras,
    goCart,
  }
}
