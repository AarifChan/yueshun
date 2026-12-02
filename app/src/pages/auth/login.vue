<script lang="ts" setup>
import { onLoad } from '@dcloudio/uni-app'
import { getWecomConfig, WECOM_CODE } from '@/api/login'
import { useTokenStore } from '@/store/token'
import { disableDevAutoLogin } from '@/utils/devAutoLogin'

definePage({
  style: {
    navigationBarTitleText: '登录',
    navigationBarBackgroundColor: '#ffffff',
    navigationBarTextStyle: 'black',
    disableScroll: true,
  },
})

const APP_VERSION = 'V1.0.0'

const tokenStore = useTokenStore()
const redirectUrl = ref('')
const agreed = ref(false)
const loading = ref(false)
const showInviteGuide = ref(false)
const inviteQrUrl = ref('')

onLoad((options) => {
  if (options?.redirect) {
    redirectUrl.value = decodeURIComponent(options.redirect)
  }
})

function tipNeedAgreement() {
  uni.showToast({ title: '请先阅读并勾选服务协议', icon: 'none' })
}

function navigateAfterLogin() {
  const target = redirectUrl.value
  if (target && !target.startsWith('/pages/auth/login')) {
    const path = target.split('?')[0]
    if (
      path === '/pages/me/me'
      || path.startsWith('/pages/index')
      || path.startsWith('/pages/category')
      || path.startsWith('/pages/cart')
      || path.startsWith('/pages/quick-order')
    ) {
      uni.switchTab({ url: path })
      return
    }
    uni.redirectTo({ url: target })
    return
  }
  uni.switchTab({ url: '/pages/me/me' })
}

function skipLogin() {
  const pages = getCurrentPages()
  if (pages.length > 1) {
    uni.navigateBack()
    return
  }
  uni.switchTab({ url: '/pages/me/me' })
}

function openAgreement() {
  uni.navigateTo({ url: '/pages/auth/service-agreement' })
}

function openPrivacy() {
  uni.navigateTo({ url: '/pages/auth/privacy-policy' })
}

async function doWecomLogin(e: any) {
  if (!agreed.value) {
    tipNeedAgreement()
    return
  }
  const code = e?.detail?.code
  if (!code) {
    if (e?.detail?.errMsg && String(e.detail.errMsg).includes('fail')) {
      uni.showToast({ title: '手机号授权失败，请重试', icon: 'none' })
    }
    return
  }
  loading.value = true
  try {
    await tokenStore.wecomMpLogin(code)
    navigateAfterLogin()
  }
  catch (err: any) {
    if (err?.code === WECOM_CODE.NOT_MEMBER) {
      inviteQrUrl.value = err?.data?.inviteQrUrl || ''
      if (!inviteQrUrl.value) {
        try {
          inviteQrUrl.value = (await getWecomConfig()).inviteQrUrl
        }
        catch { /* 配置也没有就只显示文案 */ }
      }
      showInviteGuide.value = true
    }
    else if (err?.code === WECOM_CODE.NOT_REGISTERED) {
      uni.showToast({ title: '请联系管理员在后台添加员工档案', icon: 'none' })
    }
    else {
      uni.showToast({ title: err?.message || '登录失败，请重试', icon: 'none' })
    }
  }
  finally {
    loading.value = false
  }
}

async function handlePhoneLogin() {
  if (!agreed.value) {
    tipNeedAgreement()
    return
  }
  if (import.meta.env.DEV && import.meta.env.VITE_DEV_LOGIN_USERNAME && import.meta.env.VITE_DEV_LOGIN_PASSWORD) {
    loading.value = true
    try {
      await tokenStore.loginSilent({
        username: import.meta.env.VITE_DEV_LOGIN_USERNAME,
        password: import.meta.env.VITE_DEV_LOGIN_PASSWORD,
      })
      navigateAfterLogin()
    }
    catch (err: any) {
      uni.showToast({ title: err?.message || '登录失败，请重试', icon: 'none' })
    }
    finally {
      loading.value = false
    }
    return
  }
  uni.showToast({ title: '请在微信小程序内使用手机号快捷登录', icon: 'none' })
}

// 避免登录页被开发态自动登录直接带走，便于按截图查看未登录流程
disableDevAutoLogin()
</script>

<template>
  <view class="login-page box-border flex flex-col overflow-hidden bg-white px-32px">
    <view class="flex shrink-0 flex-col items-center pt-24px">
      <image class="h-64px w-64px" src="/static/images/ys-logo.svg" mode="aspectFit" />
      <view class="mt-12px text-20px text-#111827 font-semibold">
        即刻登录 马上下单
      </view>
    </view>

    <view class="min-h-0 flex flex-1 flex-col items-stretch justify-center">
      <!-- #ifdef MP-WEIXIN -->
      <button
        class="phone-login-btn h-44px w-full flex items-center justify-center rounded-8px bg-#2F6BFF text-16px text-white"
        open-type="getPhoneNumber"
        :disabled="loading"
        hover-class="opacity-90"
        @getphonenumber="doWecomLogin"
        @click="agreed ? undefined : tipNeedAgreement()"
      >
        手机号快捷登录
      </button>
      <!-- #endif -->
      <!-- #ifndef MP-WEIXIN -->
      <button
        class="phone-login-btn h-44px w-full flex items-center justify-center rounded-8px bg-#2F6BFF text-16px text-white"
        :disabled="loading"
        hover-class="opacity-90"
        @click="handlePhoneLogin"
      >
        手机号快捷登录
      </button>
      <!-- #endif -->

      <view class="mt-12px py-4px text-center text-15px text-#6B7280" @click="skipLogin">
        暂不登录
      </view>

      <view v-if="showInviteGuide" class="mt-16px flex flex-col items-center">
        <view class="mb-8px text-13px text-#4B5563">
          请先使用企业微信扫码加入企业
        </view>
        <image
          v-if="inviteQrUrl"
          :src="inviteQrUrl"
          class="h-120px w-120px"
          mode="aspectFit"
          show-menu-by-longpress
        />
      </view>
    </view>

    <view class="shrink-0 pb-16px">
      <view class="flex items-start justify-center text-12px text-#9CA3AF leading-18px" @click="agreed = !agreed">
        <view
          class="agree-dot mr-8px mt-1px shrink-0"
          :class="agreed ? 'agree-dot--on' : 'agree-dot--off'"
        />
        <view>
          我已阅读并同意
          <text class="text-#2F6BFF" @click.stop="openAgreement">
            《服务协议》
          </text>
          和
          <text class="text-#2F6BFF" @click.stop="openPrivacy">
            《隐私政策》
          </text>
        </view>
      </view>
      <view class="mt-8px text-center text-11px text-#9CA3AF">
        本小程序由指掌天下®提供技术支持
      </view>
      <view class="mt-2px text-center text-11px text-#9CA3AF">
        当前版本：{{ APP_VERSION }}
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.login-page {
  height: calc(100vh - var(--window-top, 0px));
  overflow: hidden;
}

.agree-dot {
  box-sizing: border-box;
  width: 16px;
  height: 16px;
  border-radius: 50%;
}

.agree-dot--off {
  border: 2px solid #8a8f99;
  background-color: #fff;
}

.agree-dot--on {
  border: 2px solid #2f6bff;
  background-color: #2f6bff;
}

.phone-login-btn {
  &::after {
    border: none;
  }
}
</style>
