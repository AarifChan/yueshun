import { useTokenStore } from '@/store/token'

let inflight: Promise<boolean> | null = null
let skippedByLogout = false

/** 用户主动退出后，当前运行期内不再自动登录，方便停留在未登录「我的」页。 */
export function disableDevAutoLogin() {
  skippedByLogout = true
  inflight = null
}

function isEnabled() {
  return import.meta.env.DEV && import.meta.env.VITE_DEV_AUTO_LOGIN === 'true'
}

/**
 * 仅在 Vite DEV 且开启 VITE_DEV_AUTO_LOGIN 时，用本地账号换 JWT。
 * production / test / 未配置账号时直接跳过。同一时间只发起一次登录。
 */
export function ensureDevAutoLogin(): Promise<boolean> {
  if (!isEnabled() || skippedByLogout) {
    return Promise.resolve(false)
  }
  if (inflight) {
    return inflight
  }
  const task = (async () => {
    const tokenStore = useTokenStore()
    if (tokenStore.updateNowTime().hasLogin) {
      return true
    }
    const username = import.meta.env.VITE_DEV_LOGIN_USERNAME
    const password = import.meta.env.VITE_DEV_LOGIN_PASSWORD
    if (!username || !password) {
      console.warn('[devAutoLogin] 已开启 VITE_DEV_AUTO_LOGIN，但未配置 VITE_DEV_LOGIN_USERNAME / VITE_DEV_LOGIN_PASSWORD（请写在 app/env/.env.development.local）')
      return false
    }
    try {
      await tokenStore.loginSilent({ username, password })
      console.log('[devAutoLogin] 本地开发已自动登录:', username)
      return true
    }
    catch (error) {
      console.error('[devAutoLogin] 自动登录失败:', error)
      return false
    }
  })()
  inflight = task
  void task.then((ok) => {
    if (!ok && inflight === task) {
      inflight = null
    }
  })
  return task
}
