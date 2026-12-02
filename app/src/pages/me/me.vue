<script lang="ts" setup>
import type { IMallMeProfile, IMallMeVisibility, IMallOrderCounts, MallFontSize, MallOrderTab } from '@/api/types/mall-me'
import { onShow } from '@dcloudio/uni-app'
import { formatMoney, getMallMe, updateMallMeSettings } from '@/api/mall-me'
import { LOGIN_PAGE } from '@/router/config'
import { useTokenStore } from '@/store/token'
import { disableDevAutoLogin } from '@/utils/devAutoLogin'
import { applyMallFontSize, mallFontSize, readMallFontSize } from '@/utils/mallFontSize'

definePage({
  style: {
    navigationBarTitleText: '我的',
    navigationBarBackgroundColor: '#2F6BFF',
    navigationBarTextStyle: 'white',
    backgroundColor: '#F5F6F8',
  },
})

const tokenStore = useTokenStore()
const isLoggedIn = computed(() => tokenStore.updateNowTime().hasLogin)

const defaultCounts: IMallOrderCounts = {
  pendingPay: 0,
  pendingAudit: 0,
  pendingShip: 0,
  pendingReceive: 0,
  returns: 0,
}

const defaultVisibility: IMallMeVisibility = {
  showPayable: true,
  showCredit: true,
  showPrepay: true,
  showPoints: true,
  showCoupons: true,
  orderPendingPay: true,
  orderPendingAudit: true,
  orderPendingDelivery: true,
  orderPendingReceive: true,
  orderReturns: true,
  svcPointMall: true,
  svcCouponCenter: true,
  svcStatement: true,
  svcFavorites: true,
  svcInvoice: true,
  svcAddress: true,
  svcDownload: true,
}

function emptyProfile(): IMallMeProfile {
  return {
    fontSize: readMallFontSize(),
    name: '',
    phone: '',
    avatar: '',
    companyName: '',
    accountName: '',
    customerId: 0,
    payable: 0,
    creditLimit: 0,
    prepaid: 0,
    points: 0,
    couponCount: 0,
    orderCounts: { ...defaultCounts },
    visibility: { ...defaultVisibility },
  }
}

const profile = ref<IMallMeProfile>(emptyProfile())
const loading = ref(false)
const fontSaving = ref(false)

const avatarSrc = computed(() => profile.value.avatar || '/static/images/default-avatar.png')
const visibility = computed(() => profile.value.visibility || defaultVisibility)
const counts = computed(() => profile.value.orderCounts || defaultCounts)

const orderEntries = computed(() => {
  if (!isLoggedIn.value) {
    return []
  }
  const v = visibility.value
  const c = counts.value
  return [
    { key: 'pendingPay' as MallOrderTab, label: '待付款', icon: 'i-carbon-wallet', color: '#F59E0B', count: c.pendingPay, visible: v.orderPendingPay },
    { key: 'pendingAudit' as MallOrderTab, label: '待审核', icon: 'i-carbon-task', color: '#3B82F6', count: c.pendingAudit, visible: v.orderPendingAudit },
    { key: 'pendingShip' as MallOrderTab, label: '待发货', icon: 'i-carbon-delivery', color: '#6366F1', count: c.pendingShip, visible: v.orderPendingDelivery },
    { key: 'pendingReceive' as MallOrderTab, label: '待收货', icon: 'i-carbon-box', color: '#10B981', count: c.pendingReceive, visible: v.orderPendingReceive },
    { key: 'returns' as MallOrderTab, label: '退货单', icon: 'i-carbon-undo', color: '#EF4444', count: c.returns, visible: v.orderReturns },
  ].filter(item => item.visible)
})

const serviceEntries = computed(() => {
  const v = visibility.value
  return [
    { key: 'points', label: '积分商城', icon: 'i-carbon-gift', color: '#F97316', path: '/pages/me/points-mall', visible: v.svcPointMall },
    { key: 'coupons', label: '领券中心', icon: 'i-carbon-ticket', color: '#EC4899', path: '/pages/me/coupon-center', visible: v.svcCouponCenter },
    { key: 'statement', label: '往来对账', icon: 'i-carbon-document', color: '#0EA5E9', path: '/pages/me/statement', visible: v.svcStatement },
    { key: 'favorites', label: '收藏商品', icon: 'i-carbon-star', color: '#F59E0B', path: '/pages/me/favorites', visible: v.svcFavorites },
    { key: 'invoices', label: '发票信息', icon: 'i-carbon-receipt', color: '#8B5CF6', path: '/pages/me/invoices', visible: v.svcInvoice },
    { key: 'addresses', label: '收货信息', icon: 'i-carbon-location', color: '#22C55E', path: '/pages/me/addresses', visible: v.svcAddress },
    { key: 'downloads', label: '下载中心', icon: 'i-carbon-download', color: '#64748B', path: '/pages/me/downloads', visible: v.svcDownload },
  ].filter(item => item.visible)
})

function resetGuestProfile() {
  profile.value = emptyProfile()
  applyMallFontSize(readMallFontSize())
}

async function loadProfile() {
  if (!isLoggedIn.value) {
    resetGuestProfile()
    return
  }
  if (loading.value) {
    return
  }
  loading.value = true
  try {
    const data = await getMallMe()
    profile.value = {
      ...emptyProfile(),
      ...data,
      orderCounts: { ...defaultCounts, ...(data.orderCounts || {}) },
      visibility: { ...defaultVisibility, ...(data.visibility || {}) },
    }
    applyMallFontSize(data.fontSize === 'large' ? 'large' : 'normal')
  }
  catch (err) {
    console.error('加载「我的」失败', err)
  }
  finally {
    loading.value = false
  }
}

async function changeFontSize(value: MallFontSize) {
  if (fontSaving.value || mallFontSize.value === value) {
    return
  }
  applyMallFontSize(value)
  if (!isLoggedIn.value) {
    return
  }
  fontSaving.value = true
  try {
    await updateMallMeSettings({ fontSize: value })
  }
  catch (err) {
    console.error('保存字体设置失败', err)
  }
  finally {
    fontSaving.value = false
  }
}

function openLogin() {
  uni.navigateTo({ url: `${LOGIN_PAGE}?redirect=${encodeURIComponent('/pages/me/me')}` })
}

function openOrders(tab: MallOrderTab | 'all' = 'all') {
  uni.navigateTo({ url: `/pages/me/orders?tab=${tab}` })
}

function openService(path: string) {
  uni.navigateTo({ url: path })
}

function handleLogout() {
  uni.showModal({
    title: '提示',
    content: '确定要退出登录吗？',
    success: async (res) => {
      if (!res.confirm) {
        return
      }
      disableDevAutoLogin()
      await tokenStore.logout()
      resetGuestProfile()
      uni.showToast({ title: '已退出登录', icon: 'none' })
    },
  })
}

onShow(() => {
  void loadProfile()
})
</script>

<template>
  <view class="me-page box-border min-h-screen bg-#F5F6F8 pb-50px">
    <view class="me-header px-16px pb-20px pt-12px text-white">
      <view class="flex items-center">
        <image class="h-56px w-56px shrink-0 rounded-full bg-white/20" :src="avatarSrc" mode="aspectFill" />
        <view class="ml-12px min-w-0 flex-1">
          <template v-if="isLoggedIn">
            <view class="truncate text-18px font-semibold">
              {{ profile.name || '已登录' }}
            </view>
            <view class="mt-4px truncate text-12px text-white/80">
              {{ profile.accountName || profile.companyName || '' }}
            </view>
          </template>
          <view v-else class="text-18px font-semibold" @click="openLogin">
            立即登录
          </view>
        </view>
        <view v-if="isLoggedIn" class="ml-8px shrink-0 text-right">
          <view v-if="visibility.showPayable" class="mb-8px">
            <view class="text-11px text-white/75">
              应付款(元)
            </view>
            <view class="mt-2px text-16px font-semibold">
              {{ formatMoney(profile.payable) }}
            </view>
          </view>
          <view v-if="visibility.showCredit">
            <view class="text-11px text-white/75">
              信用额度(元)
            </view>
            <view class="mt-2px text-16px font-semibold">
              {{ formatMoney(profile.creditLimit) }}
            </view>
          </view>
        </view>
      </view>
    </view>

    <view class="relative z-1 px-12px -mt-8px">
      <view v-if="visibility.showPrepay || visibility.showPoints || visibility.showCoupons" class="mb-12px rounded-12px bg-white px-8px py-16px shadow-[0_4px_12px_rgba(15,23,42,0.04)]">
        <view class="mb-12px px-8px text-15px text-#1F2937 font-semibold">
          我的资产
        </view>
        <view class="flex">
          <view v-if="visibility.showPrepay" class="flex-1 text-center">
            <view class="text-18px text-#1F2937 font-semibold">
              {{ isLoggedIn ? formatMoney(profile.prepaid) : '--' }}
            </view>
            <view class="mt-4px text-12px text-#6B7280">
              预付款(元)
            </view>
          </view>
          <view v-if="visibility.showPoints" class="flex-1 text-center">
            <view class="text-18px text-#1F2937 font-semibold">
              {{ isLoggedIn ? (profile.points || 0) : '--' }}
            </view>
            <view class="mt-4px text-12px text-#6B7280">
              积分
            </view>
          </view>
          <view v-if="visibility.showCoupons" class="flex-1 text-center">
            <view class="text-18px text-#1F2937 font-semibold">
              {{ isLoggedIn ? (profile.couponCount || 0) : '--' }}
            </view>
            <view class="mt-4px text-12px text-#6B7280">
              优惠券
            </view>
          </view>
        </view>
      </view>

      <view v-if="isLoggedIn && orderEntries.length" class="mb-12px rounded-12px bg-white px-8px py-16px shadow-[0_4px_12px_rgba(15,23,42,0.04)]">
        <view class="mb-16px flex items-center justify-between px-8px">
          <view class="text-15px text-#1F2937 font-semibold">
            我的订单
          </view>
          <view class="flex items-center text-12px text-#9CA3AF" @click="openOrders('all')">
            查看全部订单
            <view class="i-carbon-chevron-right ml-2px text-12px" />
          </view>
        </view>
        <view class="flex">
          <view
            v-for="item in orderEntries"
            :key="item.key"
            class="relative flex-1 text-center"
            @click="openOrders(item.key)"
          >
            <view class="relative mx-auto h-28px w-28px">
              <view class="absolute inset-0 flex items-center justify-center text-22px" :class="item.icon" :style="{ color: item.color }" />
              <view
                v-if="item.count > 0"
                class="absolute min-w-16px rounded-8px bg-#EF4444 px-4px text-center text-10px text-white leading-16px -right-8px -top-6px"
              >
                {{ item.count > 99 ? '99+' : item.count }}
              </view>
            </view>
            <view class="mt-8px text-12px text-#4B5563">
              {{ item.label }}
            </view>
          </view>
        </view>
      </view>

      <view v-if="serviceEntries.length" class="mb-12px rounded-12px bg-white px-8px py-16px shadow-[0_4px_12px_rgba(15,23,42,0.04)]">
        <view class="mb-8px px-8px text-15px text-#1F2937 font-semibold">
          我的服务
        </view>
        <view class="flex flex-wrap">
          <view
            v-for="item in serviceEntries"
            :key="item.key"
            class="mb-8px w-1/4 py-10px text-center"
            @click="openService(item.path)"
          >
            <view class="mx-auto h-40px w-40px flex items-center justify-center rounded-12px text-22px text-white" :style="{ backgroundColor: item.color }">
              <view :class="item.icon" />
            </view>
            <view class="mt-8px text-12px text-#4B5563">
              {{ item.label }}
            </view>
          </view>
        </view>
      </view>

      <view class="mb-12px rounded-12px bg-white px-8px py-16px shadow-[0_4px_12px_rgba(15,23,42,0.04)]">
        <view class="mb-12px px-8px text-15px text-#1F2937 font-semibold">
          我的设置
        </view>
        <view class="flex items-center justify-between px-8px">
          <view class="text-14px text-#4B5563">
            商品字体大小
          </view>
          <view class="flex overflow-hidden border border-#D1D5DB rounded-full">
            <view
              class="px-14px py-4px text-13px"
              :class="mallFontSize === 'normal' ? 'bg-#2F6BFF text-white' : 'bg-white text-#4B5563'"
              @click="changeFontSize('normal')"
            >
              正常
            </view>
            <view
              class="px-14px py-4px text-13px"
              :class="mallFontSize === 'large' ? 'bg-#2F6BFF text-white' : 'bg-white text-#4B5563'"
              @click="changeFontSize('large')"
            >
              偏大
            </view>
          </view>
        </view>
      </view>

      <view
        v-if="isLoggedIn"
        class="mb-16px rounded-12px bg-white py-14px text-center text-15px text-#374151"
        @click="handleLogout"
      >
        退出登录
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.me-header {
  background: linear-gradient(180deg, #2f6bff 0%, #4b86ff 100%);
}
</style>
