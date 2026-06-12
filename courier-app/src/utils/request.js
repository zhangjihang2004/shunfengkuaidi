import { useUserStore } from '@/stores/user'

// #ifdef H5
const BASE_URL = ''
// #endif
// #ifndef H5
const BASE_URL = 'http://localhost:8889'
// #endif

function request({ url, method = 'GET', data, header = {}, showLoading = true }) {
  return new Promise((resolve, reject) => {
    if (showLoading) {
      uni.showLoading({ title: '加载中...', mask: true })
    }

    const userStore = useUserStore()
    const headers = {
      'Content-Type': 'application/json',
      ...header
    }
    if (userStore.token) {
      headers['Authorization'] = `Bearer ${userStore.token}`
    }

    uni.request({
      url: url.startsWith('http') ? url : BASE_URL + url,
      method,
      data,
      header: headers,
      success: (res) => {
        if (showLoading) uni.hideLoading()
        if (res.statusCode === 401 || res.statusCode === 403) {
          userStore.logout()
          uni.reLaunch({ url: '/pages/login/index' })
          reject(new Error('登录已过期，请重新登录'))
          return
        }
        if (res.statusCode >= 200 && res.statusCode < 300) {
          resolve(res.data)
        } else {
          const msg = res.data?.msg || res.data?.message || `请求失败(${res.statusCode})`
          uni.showToast({ title: msg, icon: 'none', duration: 2000 })
          reject(new Error(msg))
        }
      },
      fail: (err) => {
        if (showLoading) uni.hideLoading()
        uni.showToast({ title: '网络连接失败', icon: 'none', duration: 2000 })
        reject(err)
      }
    })
  })
}

export function get(url, data) {
  return request({ url, method: 'GET', data })
}

export function post(url, data) {
  return request({ url, method: 'POST', data })
}

export default request
